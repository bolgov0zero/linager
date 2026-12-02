import LinagerKit
import Network
import SwiftUI
import WebKit

/// The certificate a resource showed in the handshake: what it says, and whether it is valid for the name by the authorities of the phone.
struct WebCertificate: Equatable {
    let info: CertInfo?
    let valid: Bool
}

/// What the proxy talks to on the side of the resource: the tunnel itself for http, the tunnel under TLS for https.
protocol WebUpstream: AnyObject, Sendable {
    var incoming: AsyncStream<Data> { get }
    func send(_ data: Data) async -> Bool
    func close()
}

extension ByteTunnel: WebUpstream {}

/// Why a secure connection to a resource was refused.
enum WebTLSError: LocalizedError {
    case changed, untrusted, failed(String)

    var errorDescription: String? {
        switch self {
        case .changed: L("web.cert.changed")
        case .untrusted: L("web.cert.untrusted")
        case .failed(let s): s.isEmpty ? L("web.tls.failed") : L("web.tls.failedWhy", s)
        }
    }
}

/// A loopback listener that carries every connection of the web view to the address of a resource through the tunnel of the server and its
/// agent. The first head of each request is rewritten for the resource (WebHead); the rest is bytes both ways. It lives while the screen of the
/// resource is open.
final class WebProxy: @unchecked Sendable {
    private let target: WebTarget
    private let tlsMode: String
    private let tlsPin: String
    private let open: @Sendable () async throws -> ByteTunnel
    private let queue = DispatchQueue(label: "app.linager.webproxy")
    private var listener: NWListener?
    private let lock = NSLock()
    private var connections: [ObjectIdentifier: NWConnection] = [:]
    private var tunnels: [ObjectIdentifier: any WebUpstream] = [:]

    init(target: WebTarget, tlsMode: String = "off", tlsPin: String = "", open: @escaping @Sendable () async throws -> ByteTunnel) {
        self.target = target
        self.tlsMode = tlsMode
        self.tlsPin = tlsPin
        self.open = open
    }

    /// For an https address: a connection is made and its certificate judged now, so that a refusal is told on the screen of the resource and
    /// not as the text of a page.
    func check() async throws -> WebCertificate? {
        guard target.isSecure else { return nil }
        let u = try await upstream()
        let c = (u as? TLSUpstream)?.certificate
        u.close()
        return c
    }

    /// The side of the resource of a connection: a tunnel, and for https the TLS of the phone over it.
    private func upstream() async throws -> any WebUpstream {
        let tunnel = try await open()
        guard target.isSecure else { return tunnel }
        let u = TLSUpstream(tunnel: tunnel, host: target.host, mode: tlsMode, pin: tlsPin, queue: queue)
        do {
            try await u.connect()
        } catch {
            u.close()
            throw error
        }
        return u
    }

    /// Starts listening on a port of the loopback and says which.
    func start() async throws -> UInt16 {
        let params = NWParameters.tcp
        params.requiredInterfaceType = .loopback
        let l = try NWListener(using: params)
        listener = l
        l.newConnectionHandler = { [weak self] c in self?.accept(c) }
        return try await withCheckedThrowingContinuation { (cont: CheckedContinuation<UInt16, Error>) in
            let once = Once()
            l.stateUpdateHandler = { state in
                switch state {
                case .ready:
                    if let port = l.port?.rawValue, once.take() { cont.resume(returning: port) }
                case .failed(let e):
                    if once.take() { cont.resume(throwing: e) }
                default: break
                }
            }
            l.start(queue: queue)
        }
    }

    func stop() {
        listener?.cancel()
        listener = nil
        let (cs, ts) = lock.withLock { (Array(connections.values), Array(tunnels.values)) }
        cs.forEach { $0.cancel() }
        ts.forEach { $0.close() }
    }

    private final class Once: @unchecked Sendable {
        private let lock = NSLock()
        private var done = false
        func take() -> Bool { lock.withLock { if done { return false }; done = true; return true } }
    }

    // MARK: one connection

    private func accept(_ c: NWConnection) {
        let id = ObjectIdentifier(c)
        lock.withLock { connections[id] = c }
        c.stateUpdateHandler = { [weak self] state in
            if case .cancelled = state { self?.forget(id) }
            if case .failed = state { c.cancel() }
        }
        c.start(queue: queue)
        Task { await self.serve(c, id: id) }
    }

    private func forget(_ id: ObjectIdentifier) {
        let t = lock.withLock { () -> (any WebUpstream)? in
            connections[id] = nil
            return tunnels.removeValue(forKey: id)
        }
        t?.close()
    }

    private func serve(_ c: NWConnection, id: ObjectIdentifier) async {
        // the head of the request is read whole, rewritten, and sent first
        var buffer = Data()
        var headEnd: Int?
        while headEnd == nil {
            guard let chunk = await receive(c) else { c.cancel(); return }
            buffer.append(chunk)
            headEnd = WebHead.end(of: buffer)
            if buffer.count > 64 * 1024, headEnd == nil { c.cancel(); return }
        }
        let tunnel: any WebUpstream
        do {
            tunnel = try await upstream()
        } catch {
            await reply(c, status: "502 Bad Gateway", text: error.localizedDescription)
            return
        }
        lock.withLock { tunnels[id] = tunnel }
        let end = headEnd ?? buffer.count
        let rewritten = WebHead.rewrite(buffer.prefix(end), for: target)
        guard await tunnel.send(rewritten.data) else { c.cancel(); return }
        if buffer.count > end { _ = await tunnel.send(buffer.suffix(from: end)) }

        // the resource to the web view
        let down = Task {
            for await d in tunnel.incoming {
                guard await send(c, d) else { break }
            }
            c.cancel()
        }
        // the web view to the resource
        while let chunk = await receive(c) {
            if await !tunnel.send(chunk) { break }
        }
        down.cancel()
        tunnel.close()
        c.cancel()
    }

    private func receive(_ c: NWConnection) async -> Data? { await Self.receive(c) }

    private func send(_ c: NWConnection, _ d: Data) async -> Bool { await Self.send(c, d) }

    fileprivate static func send(_ c: NWConnection, _ d: Data) async -> Bool {
        await withCheckedContinuation { cont in
            c.send(content: d, completion: .contentProcessed { cont.resume(returning: $0 == nil) })
        }
    }

    /// The next bytes of a connection; nil when it ended.
    fileprivate static func receive(_ c: NWConnection) async -> Data? {
        while true {
            let r: (Data?, Bool) = await withCheckedContinuation { cont in
                c.receive(minimumIncompleteLength: 1, maximumLength: 64 * 1024) { data, _, isComplete, error in
                    cont.resume(returning: (data, isComplete || error != nil))
                }
            }
            if let d = r.0, !d.isEmpty { return d }
            if r.1 { return nil }
        }
    }

    private func reply(_ c: NWConnection, status: String, text: String) async {
        let body = text
        let head = "HTTP/1.1 \(status)\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: \(body.utf8.count)\r\nConnection: close\r\n\r\n\(body)"
        _ = await send(c, Data(head.utf8))
        c.cancel()
    }
}

// MARK: TLS over the tunnel

/// TLS of the phone over a tunnel. The Network framework only runs TLS over its own TCP, so a pair of loopback connections stands between: the
/// TLS client connects to a listener of the loopback, and what the listener hears (the bytes of TLS) goes into the tunnel, what the tunnel
/// brings goes back. What the client writes and reads is plain HTTP. The certificate is judged as the desktop application judges it: "pin"
/// accepts only the fingerprint the server keeps, "verify" a certificate that is valid for the name, "off" any.
final class TLSUpstream: WebUpstream, @unchecked Sendable {
    let incoming: AsyncStream<Data>
    private let continuation: AsyncStream<Data>.Continuation
    private let tunnel: ByteTunnel
    private let host: String
    private let mode: String
    private let pin: String
    private let queue: DispatchQueue
    private let lock = NSLock()
    private var listener: NWListener?
    private var inner: NWConnection?
    private var outer: NWConnection?
    private let verdict = Verdict()

    /// What the check of the certificate found (the framework itself only says that the handshake failed).
    private final class Verdict: @unchecked Sendable {
        private let lock = NSLock()
        private var value: WebTLSError?
        private var seen: WebCertificate?
        var error: WebTLSError? { get { lock.withLock { value } } set { lock.withLock { value = newValue } } }
        var certificate: WebCertificate? { get { lock.withLock { seen } } set { lock.withLock { seen = newValue } } }
    }

    private final class Once: @unchecked Sendable {
        private let lock = NSLock()
        private var done = false
        func take() -> Bool { lock.withLock { if done { return false }; done = true; return true } }
    }

    init(tunnel: ByteTunnel, host: String, mode: String, pin: String, queue: DispatchQueue) {
        self.tunnel = tunnel
        self.host = host
        self.mode = mode
        self.pin = pin
        self.queue = queue
        var c: AsyncStream<Data>.Continuation!
        incoming = AsyncStream(bufferingPolicy: .unbounded) { c = $0 }
        continuation = c
    }

    /// The certificate the resource showed (nil before the handshake).
    var certificate: WebCertificate? { verdict.certificate }

    func connect() async throws {
        let params = NWParameters.tcp
        params.requiredInterfaceType = .loopback
        let l = try NWListener(using: params)
        lock.withLock { listener = l }
        l.newConnectionHandler = { [weak self] c in self?.adopt(c) }
        let port: UInt16 = try await withCheckedThrowingContinuation { cont in
            let once = Once()
            l.stateUpdateHandler = { state in
                switch state {
                case .ready:
                    if let p = l.port?.rawValue, once.take() { cont.resume(returning: p) }
                case .failed(let e):
                    if once.take() { cont.resume(throwing: e) }
                default: break
                }
            }
            l.start(queue: queue)
        }
        guard let nwPort = NWEndpoint.Port(rawValue: port) else { throw WebTLSError.failed("") }
        let o = NWConnection(host: "127.0.0.1", port: nwPort, using: tlsParameters())
        lock.withLock { outer = o }
        try await withCheckedThrowingContinuation { (cont: CheckedContinuation<Void, Error>) in
            let once = Once()
            let verdict = verdict
            o.stateUpdateHandler = { [weak self] state in
                switch state {
                case .ready:
                    if once.take() { cont.resume() }
                case .failed(let e), .waiting(let e):
                    if once.take() { cont.resume(throwing: verdict.error ?? WebTLSError.failed(e.localizedDescription)) }
                    if case .failed = state { self?.finish() }
                case .cancelled:
                    if once.take() { cont.resume(throwing: verdict.error ?? WebTLSError.failed("")) }
                    self?.finish()
                default: break
                }
            }
            o.start(queue: queue)
            // a resource that does not answer the handshake
            queue.asyncAfter(deadline: .now() + 15) { if once.take() { cont.resume(throwing: WebTLSError.failed("")); o.cancel() } }
        }
        l.cancel()
        Task { [weak self] in
            while let d = await WebProxy.receive(o) { self?.continuation.yield(d) }
            self?.finish()
        }
    }

    func send(_ data: Data) async -> Bool {
        guard let o = lock.withLock({ outer }) else { return false }
        return await WebProxy.send(o, data)
    }

    func close() {
        let (l, i, o) = lock.withLock { (listener, inner, outer) }
        l?.cancel()
        i?.cancel()
        o?.cancel()
        tunnel.close()
        finish()
    }

    private func finish() { continuation.finish() }

    /// The listener hears the TLS client: its bytes are the ones the tunnel carries.
    private func adopt(_ c: NWConnection) {
        let first: Bool = lock.withLock {
            if inner != nil { return false }
            inner = c
            return true
        }
        guard first else { c.cancel(); return }
        c.start(queue: queue)
        let tunnel = tunnel
        Task {
            for await d in tunnel.incoming {
                guard await WebProxy.send(c, d) else { break }
            }
            c.cancel()
        }
        Task {
            while let d = await WebProxy.receive(c) {
                if await !tunnel.send(d) { break }
            }
            tunnel.close()
            c.cancel()
        }
    }

    private func tlsParameters() -> NWParameters {
        let options = NWProtocolTLS.Options()
        let sec = options.securityProtocolOptions
        // a name goes into the handshake (SNI), an address does not
        if IPv4Address(host) == nil, IPv6Address(host) == nil { sec_protocol_options_set_tls_server_name(sec, host) }
        sec_protocol_options_set_min_tls_protocol_version(sec, .TLSv12)
        let mode = mode, pin = pin, host = host, verdict = verdict
        sec_protocol_options_set_verify_block(sec, { _, secTrust, complete in
            let trust = sec_trust_copy_ref(secTrust).takeRetainedValue()
            let leaf = (SecTrustCopyCertificateChain(trust) as? [SecCertificate])?.first
            let der = leaf.map { SecCertificateCopyData($0) as Data }
            // valid by the authorities of the phone for the name of the address (told on the card of the connection whatever the mode)
            SecTrustSetPolicies(trust, SecPolicyCreateSSL(true, host as CFString))
            var err: CFError?
            let valid = SecTrustEvaluateWithError(trust, &err)
            verdict.certificate = WebCertificate(info: der.flatMap { CertInfo(der: $0) }, valid: valid)
            switch mode {
            case "pin":
                let ok = der.map { CertPin.pin(of: $0) == pin && !pin.isEmpty } ?? false
                if !ok { verdict.error = .changed }
                complete(ok)
            case "verify":
                if !valid { verdict.error = .untrusted }
                complete(valid)
            default:
                complete(true)
            }
        }, queue)
        let params = NWParameters(tls: options, tcp: NWProtocolTCP.Options())
        params.requiredInterfaceType = .loopback
        return params
    }
}

// MARK: the web view

/// A web view that loads one address of the loopback. A link that leaves for another address is sent through the same tunnel when it is the
/// address of the resource, and is not followed otherwise.
struct WebPage: UIViewRepresentable {
    /// Keeps the web view while the resource is minimized.
    let session: WebSession
    let url: URL
    let target: WebTarget
    let port: UInt16
    let state: WebPageState
    let auth: WebAuth
    let onBlocked: (String) -> Void

    func makeCoordinator() -> Coordinator { session.coordinator ?? Coordinator(self) }

    func makeUIView(context: Context) -> WKWebView {
        if let v = session.view {
            v.removeFromSuperview()
            return v
        }
        let cfg = WKWebViewConfiguration()
        cfg.websiteDataStore = .nonPersistent()
        // a page that forbids zooming (user-scalable=no) may still be pinched, as in Safari
        cfg.ignoresViewportScaleLimits = true
        WebLogin.install(on: cfg.userContentController, zoom: state.zoom)
        let v = WKWebView(frame: .zero, configuration: cfg)
        v.navigationDelegate = context.coordinator
        v.isOpaque = false
        v.backgroundColor = .white
        v.scrollView.contentInsetAdjustmentBehavior = .automatic
        context.coordinator.observe(v)
        session.view = v
        session.coordinator = context.coordinator
        state.view = v
        v.load(URLRequest(url: url))
        return v
    }

    func updateUIView(_ v: WKWebView, context: Context) {
        // the screen is another one after a minimize: what it says goes to it
        context.coordinator.parent = self
        if context.coordinator.tick != state.reloadTick {
            context.coordinator.tick = state.reloadTick
            if v.url == nil { v.load(URLRequest(url: url)) } else { v.reload() }
        }
    }

    @MainActor
    final class Coordinator: NSObject, WKNavigationDelegate {
        var parent: WebPage
        var tick = 0
        private var obs: [NSKeyValueObservation] = []

        init(_ p: WebPage) { parent = p }

        func observe(_ v: WKWebView) {
            obs = [
                v.observe(\.estimatedProgress, options: [.new]) { [weak self] v, _ in Task { @MainActor in self?.parent.state.progress = v.estimatedProgress } },
                v.observe(\.isLoading, options: [.new]) { [weak self] v, _ in Task { @MainActor in self?.parent.state.loading = v.isLoading } },
            ]
        }

        func webView(_ webView: WKWebView, didStartProvisionalNavigation navigation: WKNavigation!) { parent.auth.navigationStarted() }

        /// HTTP Basic and Digest: without this the page ends as the bare "Unauthorized".
        func webView(_ webView: WKWebView, didReceive challenge: URLAuthenticationChallenge,
                     completionHandler: @escaping @MainActor @Sendable (URLSession.AuthChallengeDisposition, URLCredential?) -> Void) {
            parent.auth.handle(challenge.protectionSpace, failures: challenge.previousFailureCount, port: Int(parent.port), answer: completionHandler)
        }

        func webView(_ webView: WKWebView, didCommit navigation: WKNavigation!) { parent.state.apply() }

        func webView(_ webView: WKWebView, didFinish navigation: WKNavigation!) { parent.state.apply() }

        func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction, decisionHandler: @escaping @MainActor (WKNavigationActionPolicy) -> Void) {
            guard let u = action.request.url, let host = u.host else { decisionHandler(.allow); return }
            if host == "127.0.0.1" || host == "localhost" || u.scheme == "about" || u.scheme == "blob" || u.scheme == "data" { decisionHandler(.allow); return }
            // an absolute link to the resource itself (a redirect to the name of the host) is the same page through the tunnel
            if host.lowercased() == parent.target.host.lowercased(),
               var c = URLComponents(url: u, resolvingAgainstBaseURL: false) {
                c.scheme = "http"
                c.host = "127.0.0.1"
                c.port = Int(parent.port)
                if let local = c.url {
                    decisionHandler(.cancel)
                    webView.load(URLRequest(url: local))
                    return
                }
            }
            parent.onBlocked(host)
            decisionHandler(.cancel)
        }
    }
}
