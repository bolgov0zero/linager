import Foundation
import Observation

// HTTP sign-in (Basic, Digest) of a web resource. A web view of iOS has no window of its own for the name and the password: without an
// answer from the application it shows the bare "Unauthorized". WebKit does the signing itself (Digest too), so the application only has to
// ask the person and hand over a credential. The desktop application does this in its proxy (app/internal/webproxy/basicauth.go).

/// The answer WebKit waits for when a page asks for a name and a password. Each one must be called exactly once.
public typealias WebAuthAnswer = @MainActor @Sendable (URLSession.AuthChallengeDisposition, URLCredential?) -> Void

/// What the person is asked for.
public struct WebAuthPrompt: Equatable, Identifiable, Sendable {
    public let id: Int
    public let realm: String
    /// The name and the password that were sent were refused.
    public let wrong: Bool
}

/// The requests for a sign-in of one open resource: one question at a time, every request of the same realm gets the same answer, and what was
/// typed is kept in memory only, for as long as the resource is open.
@MainActor
@Observable
public final class WebAuth {
    public private(set) var prompt: WebAuthPrompt?

    private struct Waiting {
        let realm: String
        let wrong: Bool
        let answer: WebAuthAnswer
    }

    private var waiting: [Waiting] = []
    private var known: [String: URLCredential] = [:]
    private var declined: Set<String> = []
    private var serial = 0

    public init() {}

    /// A challenge of the web view. Only the resource itself (the loopback listener on `port`) may be answered: a page can pull a picture from
    /// another address, and that address is never asked about and never gets what was typed.
    public func handle(_ space: URLProtectionSpace, failures: Int, port: Int, answer: @escaping WebAuthAnswer) {
        let method = space.authenticationMethod
        guard method == NSURLAuthenticationMethodHTTPBasic || method == NSURLAuthenticationMethodHTTPDigest,
              space.host == "127.0.0.1", space.port == port, !space.isProxy() else {
            answer(.performDefaultHandling, nil)
            return
        }
        let realm = space.realm ?? ""
        if failures > 0 {
            known[realm] = nil
        } else if let c = known[realm] {
            answer(.useCredential, c)
            return
        }
        // the person closed the question: the page shows the answer of the resource until it is loaded again
        if declined.contains(realm) {
            answer(.performDefaultHandling, nil)
            return
        }
        waiting.append(Waiting(realm: realm, wrong: failures > 0, answer: answer))
        if prompt == nil { askNext() }
    }

    public func submit(_ id: Int, user: String, password: String) {
        guard let p = prompt, p.id == id else { return }
        let c = URLCredential(user: user, password: password, persistence: .forSession)
        known[p.realm] = c
        resolve(p.realm, .useCredential, c)
    }

    public func cancel(_ id: Int) {
        guard let p = prompt, p.id == id else { return }
        declined.insert(p.realm)
        resolve(p.realm, .performDefaultHandling, nil)
    }

    /// A new page was asked for: a question that was closed may be asked again.
    public func navigationStarted() { declined.removeAll() }

    /// The resource is closed or opened anew: nothing stays, and every request that waits is let go.
    public func reset() {
        let left = waiting
        waiting = []
        known = [:]
        declined = []
        prompt = nil
        left.forEach { $0.answer(.performDefaultHandling, nil) }
    }

    private func resolve(_ realm: String, _ disposition: URLSession.AuthChallengeDisposition, _ credential: URLCredential?) {
        let done = waiting.filter { $0.realm == realm }
        waiting.removeAll { $0.realm == realm }
        prompt = nil
        askNext()
        done.forEach { $0.answer(disposition, credential) }
    }

    private func askNext() {
        guard let first = waiting.first else { return }
        serial += 1
        prompt = WebAuthPrompt(id: serial, realm: first.realm, wrong: first.wrong)
    }
}
