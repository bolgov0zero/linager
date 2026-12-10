import LinagerKit
import SwiftUI
import WebKit

/// What a web resource that is open keeps while its screen is minimized: the tunnel, the page itself, and what is known of the certificate.
@MainActor
@Observable
final class WebSession {
    enum Phase: Equatable { case starting, ready(UInt16), failed(String) }

    let resource: WebResource
    let page = WebPageState()
    let auth = WebAuth()
    var phase: Phase = .starting
    var certificate: WebCertificate?
    /// Counts the tries: a change of it starts the tunnel and the page anew.
    var attempt = 0
    @ObservationIgnored var view: WKWebView?
    @ObservationIgnored var coordinator: WebPage.Coordinator?
    @ObservationIgnored private var proxy: WebProxy?
    @ObservationIgnored private var started = -1
    @ObservationIgnored private var closed = false

    init(resource: WebResource) {
        self.resource = resource
        page.bind(resourceID: resource.id)
    }

    var isOver: Bool {
        if case .failed = phase { return true }
        return false
    }

    /// Opens the tunnel of the current try (once: the screen may come and go). The audit journal is told once.
    func start(_ model: AppModel, live: WebResource) {
        guard started != attempt else { return }
        started = attempt
        let try_ = attempt
        auth.reset()
        proxy?.stop()
        drop()
        phase = .starting
        guard let t = resource.target else { phase = .failed(L("web.badAddress")); return }
        let id = resource.id
        let p = WebProxy(target: t, tlsMode: live.tlsMode, tlsPin: live.tlsPin) { try await model.openWebTunnel(resourceID: id) }
        Task {
            do {
                let certificate = try await p.check()
                let port = try await p.start()
                guard !closed, try_ == attempt else { p.stop(); return }
                self.certificate = certificate
                proxy = p
                await model.webOpened(resourceID: id)
                phase = .ready(port)
            } catch {
                p.stop()
                if !closed, try_ == attempt { phase = .failed(failText(error)) }
            }
        }
    }

    private func drop() {
        view = nil
        coordinator = nil
    }

    func close() {
        closed = true
        auth.reset()
        proxy?.stop()
        view?.stopLoading()
        drop()
    }
}

/// A web resource opened in the application, through the server and its agent: a head with the name and the address, the page, and a line that
/// says which agent it goes through.
struct WebScreen: View {
    let connection: LiveConnection
    let resource: WebResource

    var body: some View {
        if let web = connection.web { WebContent(web: web, resource: resource).popHost() }
    }
}

private struct WebContent: View {
    /// It lives with the connection, so a minimized resource keeps its page.
    @Bindable var web: WebSession
    let resource: WebResource
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @Environment(VaultModel.self) private var vault
    @Environment(LockModel.self) private var lock
    @Environment(\.dismiss) private var dismiss
    @Environment(\.minimizeConnection) private var minimize

    private var page: WebPageState { web.page }
    private var phase: WebSession.Phase { web.phase }
    private var auth: WebAuth { web.auth }
    private var certificate: WebCertificate? { web.certificate }

    private var live: WebResource { model.webResources.first { $0.id == resource.id } ?? resource }
    private var card: ServerCard? { model.cards.first { $0.id == resource.serverId } }
    private var target: WebTarget? { resource.target }

    var body: some View {
        VStack(spacing: 0) {
            head
            ZStack(alignment: .top) {
                switch phase {
                case .ready(let port):
                    if let t = target, let url = URL(string: "http://127.0.0.1:\(port)\(t.path)") {
                        WebPage(session: web, url: url, target: t, port: port, state: page, auth: auth) { toaster.show(L("web.blocked", $0)) }
                            .id(web.attempt)
                    }
                case .starting:
                    Color.white.overlay { ProgressView().tint(Theme.mute) }
                case .failed(let text):
                    failure(text)
                }
                if phase != .starting, page.loading { bar }
            }
            via
        }
        .background(Theme.bg.ignoresSafeArea())
        .onChange(of: web.attempt, initial: true) { web.start(model, live: live) }
        // the resource asks for a name and a password itself (HTTP Basic or Digest); the sheet goes when the question is answered or closed
        .sheet(item: Binding(get: { auth.prompt }, set: { _ in })) { WebAuthSheet(resource: live, prompt: $0, auth: auth) }
    }

    // MARK: the head

    private var head: some View {
        HStack(spacing: 2) {
            IconButton(icon: "x", label: "common.close") { dismiss() }
            IconButton(icon: "minus", label: "common.minimize") { minimize() }
            Button { card_() } label: {
                HStack(spacing: 10) {
                    Icon(resource.target?.isSecure == true ? "lock" : "alert", 16).foregroundStyle(routeColor)
                    VStack(alignment: .leading, spacing: 0) {
                        Text(resource.name).font(.ub(14.5, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                        Text(resource.address).font(.ubMono(11.5)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.middle)
                    }
                    Spacer(minLength: 0)
                }
                .padding(.horizontal, 14).frame(height: 46)
                .background(Capsule(style: .continuous).fill(Theme.chip))
                .contentShape(Capsule())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(Text("web.card.title"))
            .padding(.horizontal, 2)
            // the key: the keys of the vault for the login form of the page (the lock in front of the name is the card of the certificate)
            IconButton(icon: "key", label: "web.keys.title") { openKeys() }
            IconButton(icon: "rotate", label: "web.reload") { reload() }
            IconButton(icon: "more", label: "common.more") { menu() }
        }
        .padding(.horizontal, 6).padding(.vertical, 6)
        .background(Theme.bg)
    }

    /// As in the desktop application: green for https, amber for https whose certificate is not checked, red for http (nothing is encrypted from the server on).
    private var routeColor: Color {
        guard resource.target?.isSecure == true else { return Theme.critT }
        return live.tlsMode == "off" || live.tlsMode.isEmpty ? Theme.warnT : Theme.okT
    }

    private var bar: some View {
        GeometryReader { g in
            Rectangle().fill(Theme.accent).frame(width: g.size.width * max(0.05, page.progress)).animation(.easeOut(duration: 0.2), value: page.progress)
        }
        .frame(height: 3)
        .transition(.opacity)
    }

    private var via: some View {
        HStack(spacing: 8) {
            LevelDot(level: card.map(levelOf) ?? .off)
            Text(L("web.via", resource.serverName.isEmpty ? (card?.name ?? "") : resource.serverName)).font(.ub(12.5)).foregroundStyle(Theme.mute)
            Spacer()
        }
        .padding(.horizontal, 20).padding(.top, 8).padding(.bottom, 10)
        .background(Theme.bg)
    }

    private func failure(_ text: String) -> some View {
        VStack(spacing: 10) {
            Icon("alert", 44).foregroundStyle(Theme.crit)
            Text("web.failed.title").font(.ub(20, .bold)).foregroundStyle(Theme.fg)
            Text(text).font(.ub(14)).foregroundStyle(Theme.mute).multilineTextAlignment(.center).frame(maxWidth: 300)
            HStack(spacing: 8) {
                Button { reload() } label: {
                    Text("common.retry").font(.ub(15, .medium)).foregroundStyle(Theme.onAccent).padding(.horizontal, 18).frame(height: 44).background(Capsule().fill(Theme.accent))
                }
                .buttonStyle(.plain)
                if model.hasDevices {
                    Button { toServer() } label: {
                        Text("web.toServer").font(.ub(15, .medium)).foregroundStyle(Theme.fg).padding(.horizontal, 18).frame(height: 44).background(Capsule().fill(Theme.chip))
                    }
                    .buttonStyle(.plain)
                }
            }
            .padding(.top, 10)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Theme.bg)
    }

    // MARK: actions

    private func menu() {
        let fav = live.favorite
        pop.show(.topTrailing) {
            // the scale: the menu stays open while it is changed
            ZoomRow(page: page)
            PopRow(icon: "rotate", title: L("web.reload")) { reload() }
            PopRow(icon: "star", title: L(fav ? "act.unfavorite" : "act.favorite")) {
                Task {
                    do {
                        try await model.setWebFavorite(resourceID: resource.id, on: !fav)
                        toaster.show(L(fav ? "act.unfavorited" : "act.favorited"))
                    } catch {
                        toaster.show(failText(error))
                    }
                }
            }
            PopRow(icon: "copy", title: L("act.copyLink")) {
                UIPasteboard.general.string = resource.address
                toaster.show(L("common.copied"))
            }
            if model.hasDevices { PopRow(icon: "computer", title: L("web.toServer")) { toServer() } }
        }
    }

    /// The card of the connection: the way the certificate is judged, what it says, and whether it is the accepted one.
    private func card_() {
        guard let t = target else { return }
        let mode = live.tlsMode.isEmpty ? "off" : live.tlsMode
        pop.show(.center, width: 330) {
            VStack(alignment: .leading, spacing: 10) {
                Text("web.card.title").font(.ub(18, .bold, relativeTo: .headline)).foregroundStyle(Theme.fg)
                if !t.isSecure {
                    Text("web.card.http").font(.ub(14)).foregroundStyle(Theme.critT)
                    cardRow("web.card.address", resource.address)
                    cardRow("web.card.route", L("web.card.route.http", resource.serverName.isEmpty ? (card?.name ?? "") : resource.serverName))
                    Text("web.card.advice").font(.ub(13.5)).foregroundStyle(Theme.mute)
                } else {
                    cardRow("web.card.mode", L("web.card.mode." + mode))
                    if let info = certificate?.info {
                        cardRow("web.card.subject", info.subject)
                        cardRow("web.card.issuer", info.selfSigned ? L("web.card.self") : info.issuer)
                        if let end = info.notAfter { cardRow("web.card.until", end.formatted(date: .long, time: .omitted)) }
                        Button {
                            UIPasteboard.general.string = info.pin
                            toaster.show(L("common.copied"))
                            pop.hide()
                        } label: {
                            VStack(alignment: .leading, spacing: 2) {
                                Text("web.card.pin").font(.ub(12)).foregroundStyle(Theme.mute)
                                Text(info.pin).font(.ubMono(11.5)).foregroundStyle(Theme.fg).multilineTextAlignment(.leading)
                            }
                            .frame(maxWidth: .infinity, alignment: .leading)
                        }
                        .buttonStyle(.plain)
                        verdictLine(info: info, mode: mode)
                    } else {
                        Text("web.card.none").font(.ub(14)).foregroundStyle(Theme.mute)
                    }
                }
            }
            .padding(.horizontal, 14).padding(.top, 8).padding(.bottom, 6)
            .frame(maxWidth: .infinity, alignment: .leading)
            PopRow(icon: "check", title: L("common.ok")) {}
        }
    }

    private func cardRow(_ title: LocalizedStringKey, _ value: String) -> some View {
        VStack(alignment: .leading, spacing: 1) {
            Text(title).font(.ub(12)).foregroundStyle(Theme.mute)
            Text(value).font(.ub(14.5)).foregroundStyle(Theme.fg)
        }
    }

    @ViewBuilder private func verdictLine(info: CertInfo, mode: String) -> some View {
        let text: (String, Color) = {
            switch mode {
            case "pin": return (L("web.card.ok.pin"), Theme.okT)
            case "verify": return (L("web.card.ok.valid"), Theme.okT)
            default: return (certificate?.valid == true ? L("web.card.ok.valid") : L("web.card.off"), certificate?.valid == true ? Theme.okT : Theme.warnT)
            }
        }()
        Text(text.0).font(.ub(13.5)).foregroundStyle(text.1)
    }

    /// The keys as a menu under the head. With the vault locked and Face ID on, the face is asked for first.
    private func openKeys() {
        let show = {
            pop.show(.topTrailing, width: 350) { WebKeysPop(resource: live, page: page) { toaster.show($0) } }
        }
        guard vault.state == .locked, vault.faceIDOn else { show(); return }
        Task {
            await vault.unlockWithFaceID(context: lock.authenticated)
            show()
        }
    }

    private func reload() {
        if case .ready = phase { page.reloadTick += 1 } else { web.attempt += 1 }
    }

    private func toServer() {
        let id = resource.serverId
        dismiss()
        Task {
            try? await Task.sleep(for: .milliseconds(350))
            shell.openPage(id)
        }
    }
}

/// The scale of the page in the menu: minus, the value (a tap on it goes back to 100 %), plus. It does not close the menu.
private struct ZoomRow: View {
    let page: WebPageState

    var body: some View {
        HStack(spacing: 6) {
            step("minus", up: false, label: "web.zoom.out")
            Button { withAnimation(Theme.quick) { page.zoom = 1 } } label: {
                Text("\(Int((page.zoom * 100).rounded()))%")
                    .font(.ub(18, .medium)).monospacedDigit().foregroundStyle(Theme.fg)
                    .frame(maxWidth: .infinity).frame(height: 44)
                    .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(Text("web.zoom.reset"))
            step("plus", up: true, label: "web.zoom.in")
        }
        .padding(.horizontal, 6).padding(.vertical, 2)
    }

    private func step(_ icon: String, up: Bool, label: LocalizedStringKey) -> some View {
        let edge = up ? page.zoom >= WebZoom.steps.last! : page.zoom <= WebZoom.steps.first!
        return Button {
            UIImpactFeedbackGenerator(style: .light).impactOccurred(intensity: 0.5)
            page.zoom = WebZoom.next(page.zoom, up: up)
        } label: {
            Icon(icon, 20).foregroundStyle(Theme.accentT)
                .frame(width: 52, height: 44)
                .background(Capsule(style: .continuous).fill(Theme.chip))
                .contentShape(Capsule())
        }
        .buttonStyle(SoftPress(radius: 22))
        .disabled(edge)
        .opacity(edge ? 0.4 : 1)
        .accessibilityLabel(Text(label))
    }
}
