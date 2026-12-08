import LinagerKit
import SwiftUI

/// The updates of a Mac: a list only. macOS installs an update with the password of the owner of the disk, at the Mac.
struct MacUpdatesSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Toaster.self) private var toaster
    @State private var list: MacUpdateList?
    @State private var failure: LinagerError?
    @State private var searching = false

    var body: some View {
        SectionScroll(ready: list != nil, failure: failure, retry: { await search(force: false) }) {
            if let list {
                VStack(alignment: .leading, spacing: 12) {
                    Text("srv.mac.byHand").font(.ub(13)).foregroundStyle(Theme.mute)
                    HStack(spacing: 6) {
                        HeadButton(icon: "rotate", title: "srv.upd.check.s", enabled: card.online && !searching) { Task { await search(force: true) } }
                        if searching { ProgressView().tint(Theme.mute).controlSize(.small) }
                    }
                }
                .padding(.horizontal, 20).padding(.top, 12)
                if list.updates.isEmpty {
                    HStack(spacing: 10) {
                        Icon("check", 20).foregroundStyle(Theme.okT)
                        Text("srv.upd.uptodate").font(.ub(15)).foregroundStyle(Theme.fg)
                    }
                    .padding(.horizontal, 20).padding(.top, 20)
                } else {
                    Caption(verbatim: L("srv.upd.packages", list.updates.count)).padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 4)
                    ForEach(list.updates) { u in
                        ManageRecord(lead: { EmptyView() }, title: u.title, sub: u.version) {
                            if u.restart { Icon("power", 16).foregroundStyle(Theme.mute) }
                        }
                    }
                }
            } else if searching {
                HStack(spacing: 12) { ProgressView().tint(Theme.mute); Text("srv.mac.searching").font(.ub(14)).foregroundStyle(Theme.mute) }.padding(20)
            }
        }
        .task { if list == nil { await search(force: false) } }
    }

    private func search(force: Bool) async {
        guard !searching else { return }
        searching = true
        defer { searching = false }
        do {
            list = try await model.macUpdates(serverID: card.id, force: force)
            failure = nil
        } catch let e as LinagerError {
            if list == nil { failure = e } else { toaster.show(e.text()) }
        } catch {
            if list == nil { failure = .unreachable(error.localizedDescription) } else { toaster.show(error.localizedDescription) }
        }
    }
}
