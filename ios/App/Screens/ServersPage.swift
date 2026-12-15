import LinagerKit
import SwiftUI

// Several servers on one phone: the name of the open server over the title of a screen, the popover that switches, and the page of the Settings
// that keeps them (docs/design/mobile-servers).

extension ServerNotice {
    /// What the person is told after the change.
    var words: String {
        switch self {
        case .opened(let name): L("srv.opened", name)
        case .exists(let name): L("srv.exists", name)
        case .forgotten(let name, let opened):
            opened.map { L("srv.forgottenOpened", name, $0) } ?? L("srv.forgotten", name)
        case .signedOut(let name): L("srv.signedOut", name)
        }
    }
}

/// The small line over the title of a screen: the open server, and a chevron. A tap opens the popover of the servers.
struct ServerEyebrow: View {
    @Environment(AppModel.self) private var model
    @Environment(PopCenter.self) private var pop
    @Environment(ShellModel.self) private var shell

    var body: some View {
        if let open = model.servers.first(where: \.isCurrent) {
            // amber when this server does not answer or another one asks for the sign-in
            let attention = model.offline || model.servers.contains { !$0.isCurrent && $0.needsLogin }
            Button { showServerSwitcher(model: model, pop: pop, shell: shell) } label: {
                HStack(spacing: 6) {
                    Circle().fill(attention ? Theme.warn : Theme.ok).frame(width: 7, height: 7)
                    Text(open.title)
                        .font(.ub(11, .medium, relativeTo: .caption2))
                        .tracking(1)
                        .textCase(.uppercase)
                        .foregroundStyle(Theme.fg2)
                        .lineLimit(1)
                    Icon("down", 12).foregroundStyle(Theme.mute)
                }
                .frame(height: 22)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(Text(verbatim: L("srv.switch") + ": " + open.title))
        }
    }
}

/// The popover "Servers": every server of the phone (the open one has a check, one without a session says so), and the ways to add one or to
/// manage them.
@MainActor
func showServerSwitcher(model: AppModel, pop: PopCenter, shell: ShellModel) {
    let servers = model.servers
    pop.show(.topCenter, width: 318) {
        ForEach(servers) { s in
            PopRow(icon: "server", title: s.title, subtitle: s.address, checked: s.isCurrent ? true : nil, badge: s.needsLogin ? L("srv.needsLogin") : nil) {
                Task { await model.switchServer(to: s.id) }
            }
        }
        PopGap()
        PopRow(icon: "plus", title: L("srv.add")) { model.beginAddingServer() }
        PopRow(icon: "sliders", title: L("srv.manage")) { shell.openSettingsPage(.servers) }
    }
}

/// The menu of one server of the list: open it, sign out of it, forget it.
@MainActor
func showServerMenu(_ s: ServerEntry, model: AppModel, pop: PopCenter) {
    pop.show(.center, width: 300) {
        VStack(alignment: .leading, spacing: 2) {
            Text(s.title).font(.ub(18, .bold, relativeTo: .headline)).foregroundStyle(Theme.fg).lineLimit(1)
            Text(s.address).font(.ubMono(12.5, relativeTo: .caption)).foregroundStyle(Theme.mute).lineLimit(1)
        }
        .padding(.horizontal, 14).padding(.top, 8).padding(.bottom, 10)
        .frame(maxWidth: .infinity, alignment: .leading)
        if !s.isCurrent {
            PopRow(icon: "right", title: L("srv.openIt")) { Task { await model.switchServer(to: s.id) } }
        }
        if !s.needsLogin {
            PopRow(icon: "out", title: L("srv.signoutRow")) { Task { await model.signOutServer(s.id) } }
        }
        PopGap()
        PopRow(icon: "alert", title: L("acc.forget"), destructive: true) { askToForget(s, model: model, pop: pop) }
    }
}

/// "Forget the server?": what is erased, and where the application goes when it was the open one.
@MainActor
func askToForget(_ s: ServerEntry, model: AppModel, pop: PopCenter) {
    var text = L("acc.forget.text")
    if model.servers.count == 1 { text += " " + L("srv.forgetLast") } else if s.isCurrent { text += " " + L("srv.forgetOpen") }
    pop.ask(L("srv.forgetTitle", s.title), message: text, button: L("acc.forget")) { Task { await model.forgetServer(s.id) } }
}

/// The page "Servers" of the Settings: the servers of the phone, a way to add one. A tap on a server opens its menu.
struct ServersPage: View {
    @Environment(AppModel.self) private var model
    @Environment(PopCenter.self) private var pop

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Caption("srv.title").padding(.horizontal, 20).padding(.top, 24).padding(.bottom, 6)
            ForEach(model.servers) { s in
                Button { showServerMenu(s, model: model, pop: pop) } label: {
                    HStack(spacing: 12) {
                        LevelDot(level: s.needsLogin ? .warn : (s.isCurrent && model.offline ? .off : .ok))
                        VStack(alignment: .leading, spacing: 1) {
                            Text(s.title).font(.ub(15.5)).foregroundStyle(Theme.fg).lineLimit(1)
                            Text(s.address).font(.ubMono(12.5, relativeTo: .caption)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.middle)
                        }
                        Spacer(minLength: 8)
                        if s.needsLogin {
                            TextBadge(text: L("srv.needsLogin"), tone: .warn)
                        } else if s.isCurrent {
                            Icon("check", 20).foregroundStyle(Theme.accentT)
                        }
                    }
                    .padding(.horizontal, 20).padding(.vertical, 10)
                    .contentShape(Rectangle())
                }
                .buttonStyle(SoftPress())
                .accessibilityElement(children: .combine)
            }
            Button { model.beginAddingServer() } label: {
                HStack(spacing: 12) {
                    Icon("plus", 20)
                    Text("srv.add").font(.ub(15.5))
                }
                .foregroundStyle(Theme.accentT)
                .padding(.horizontal, 20).padding(.vertical, 13)
                .frame(maxWidth: .infinity, alignment: .leading)
                .contentShape(Rectangle())
            }
            .buttonStyle(SoftPress())
            Text("srv.listHint").font(.ub(12.5, .regular, relativeTo: .caption)).foregroundStyle(Theme.mute)
                .padding(.horizontal, 20).padding(.top, 10)
        }
    }
}
