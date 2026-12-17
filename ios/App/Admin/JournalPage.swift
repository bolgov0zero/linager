import LinagerKit
import SwiftUI

// The journal of the actions on the server (administrators): the same records and filters as in the application for a computer.

/// The groups of actions of the filter, by the prefixes the server knows them by.
let journalGroups: [(value: String, key: String)] = [
    ("auth.", "auth"), ("user.", "users"), ("snippet.", "snippets"), ("security.", "security"), ("hostuser.", "hostusers"),
    ("enroll.,server.", "servers"), ("network.", "network"), ("firewall.", "firewall"), ("files.", "files"), ("service.", "services"),
    ("stream.,terminal.", "stream"), ("desktop.", "desktop"), ("assistant.", "assistant"), ("web.", "web"), ("quicksupport.", "quicksupport"),
    ("update.", "updates"), ("docker.", "docker"), ("process.", "process"), ("virt.", "virt"), ("health.", "health"), ("warnings.", "warnings"), ("metrics.", "metrics"), ("dashboard.", "dashboard"),
    ("access.,cert.", "access"), ("connection.", "connection"), ("device.", "devices"),
]

/// The words of an action; one the application does not know is shown as the server wrote it.
func journalAction(_ action: String) -> String {
    let key = "audit.action.\(action)"
    let text = L(key)
    return text == key ? action : text
}

private func journalResult(_ result: String) -> (text: String, tone: TextBadge.Tone) {
    switch result {
    case "ok": (L("audit.result.ok"), .ok)
    case "failed": (L("audit.result.failed"), .bad)
    default: (L("audit.result.denied"), .warn)
    }
}

enum JournalSheet: Identifiable, Equatable {
    case filters
    case record(Int64)

    var id: String {
        switch self {
        case .filters: "filters"
        case .record(let i): "record:\(i)"
        }
    }
}

@MainActor
@Observable
final class JournalModel {
    private(set) var items: [AuditItem] = []
    private(set) var next: Int64 = 0
    private(set) var loading = false
    private(set) var loaded = false
    var error: String?
    var sheet: JournalSheet?
    var search = ""
    var result = ""
    var group = ""
    var actor = ""
    /// The pages read since the filters changed: the page refreshes itself only while this is the first one.
    private(set) var pages = 0
    private weak var app: AppModel?
    /// Only the newest request may change the list.
    private var asked = 0

    func attach(_ model: AppModel) { app = model }

    var query: AuditQuery {
        AuditQuery(action: group, actor: actor.trimmingCharacters(in: .whitespaces), result: result, search: search.trimmingCharacters(in: .whitespaces))
    }

    func record(_ id: Int64) -> AuditItem? { items.first { $0.id == id } }

    /// `reset`: from the newest; otherwise the older records are added.
    func load(reset: Bool) async {
        guard let app, reset || next > 0 else { return }
        asked += 1
        let mine = asked
        loading = true
        var q = query
        q.before = reset ? 0 : next
        do {
            let page = try await app.audit(q)
            guard mine == asked else { return }
            items = reset ? page.items : items + page.items
            next = page.nextBefore
            pages = reset ? 1 : pages + 1
            error = nil
        } catch {
            guard mine == asked, !Task.isCancelled else { return }
            self.error = adminErrorText(error)
        }
        loading = false
        loaded = true
    }
}

struct JournalPage: View {
    @Bindable var model: JournalModel
    @Environment(AppModel.self) private var app

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            InlineSearch(text: $model.search, prompt: "audit.search").padding(.top, 10)
            HStack(spacing: 4) {
                ForEach([("", "audit.all"), ("ok", "audit.result.ok"), ("failed", "audit.result.failed")], id: \.0) { value, key in
                    CountChip(title: L(key), on: model.result == value) { model.result = value }
                }
                Spacer(minLength: 4)
                CountChip(title: filtersTitle, on: !model.group.isEmpty || !model.actor.isEmpty) { model.sheet = .filters }
            }
            .padding(.horizontal, 16).padding(.top, 10).padding(.bottom, 6)
            if let e = model.error { FormNote(text: e).padding(.horizontal, 20).padding(.vertical, 6) }
            if model.items.isEmpty {
                if model.loaded {
                    Text("audit.empty").font(.ub(14)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).padding(.top, 40)
                } else {
                    ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 60)
                }
            }
            LazyVStack(spacing: 0) {
                ForEach(model.items) { row($0) }
            }
            if model.next > 0 {
                HStack { ShortButton(title: L("audit.more"), busy: model.loading) { Task { await model.load(reset: false) } } }
                    .padding(.horizontal, 16).padding(.top, 10)
            }
        }
        // a change of a filter reads the journal again; typing waits for a pause
        .task(id: model.query) {
            model.attach(app)
            if model.loaded { try? await Task.sleep(for: .milliseconds(400)) }
            guard !Task.isCancelled else { return }
            await model.load(reset: true)
        }
        .task {
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(15))
                if !Task.isCancelled, model.pages == 1, !model.loading { await model.load(reset: true) }
            }
        }
        .sheet(item: $model.sheet) { sheet in
            Group {
                switch sheet {
                case .filters: JournalFilterSheet(model: model)
                case .record(let id): JournalRecordSheet(record: model.record(id))
                }
            }
            .presentationDetents([.large])
            .presentationDragIndicator(.visible)
            .presentationCornerRadius(32)
        }
    }

    private var filtersTitle: String {
        journalGroups.first { $0.value == model.group }.map { L("audit.group.\($0.key)") } ?? L("audit.filters")
    }

    private func row(_ r: AuditItem) -> some View {
        Button { model.sheet = .record(r.id) } label: {
            HStack(spacing: 12) {
                Icon(r.result == "ok" ? "check" : r.result == "failed" ? "alert" : "shield", 18).foregroundStyle(Theme.fg2)
                    .frame(width: 34, height: 34)
                    .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(Theme.chip))
                VStack(alignment: .leading, spacing: 1) {
                    Text(journalAction(r.action)).font(.ub(14.5)).foregroundStyle(Theme.fg).lineLimit(2).multilineTextAlignment(.leading)
                    Text([logTime(r.ts), r.actor, r.targetName].filter { !$0.isEmpty }.joined(separator: " · ")).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1)
                }
                Spacer(minLength: 8)
                if r.result != "ok" {
                    let badge = journalResult(r.result)
                    TextBadge(text: badge.text, tone: badge.tone)
                }
            }
            .padding(.horizontal, 20).padding(.vertical, 7).frame(minHeight: 54)
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress())
    }
}

/// What the journal is narrowed to: a group of actions and a person.
private struct JournalFilterSheet: View {
    @Bindable var model: JournalModel
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        SheetFrame(title: L("audit.filters")) {
            VStack(alignment: .leading, spacing: 0) {
                AdminField(title: L("audit.actor"), text: $model.actor, prompt: L("audit.actorPrompt"))
                Caption("audit.group").padding(.horizontal, 20).padding(.bottom, 6)
                VStack(spacing: 6) {
                    ChoiceCard(title: L("audit.all"), on: model.group.isEmpty) { model.group = "" }
                    ForEach(journalGroups, id: \.value) { g in
                        ChoiceCard(title: L("audit.group.\(g.key)"), on: model.group == g.value) { model.group = g.value }
                    }
                }
            }
        } footer: {
            ShortButton(title: L("audit.reset")) {
                model.group = ""
                model.actor = ""
            }
            ShortButton(title: L("common.done"), icon: "check", primary: true) { dismiss() }
        }
    }
}

/// Everything a record says.
private struct JournalRecordSheet: View {
    let record: AuditItem?
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        SheetFrame(title: record.map { journalAction($0.action) } ?? "") {
            if let r = record {
                VStack(alignment: .leading, spacing: 0) {
                    FactRow("audit.time", Date(timeIntervalSince1970: Double(r.ts)).formatted(date: .abbreviated, time: .standard))
                    FactRow("audit.actor", r.actor.isEmpty ? "—" : r.actor)
                    FactRow("audit.target", r.targetName.isEmpty ? "—" : r.targetName)
                    FactRow("audit.result", journalResult(r.result).text)
                    FactRow("audit.ip", r.clientIP.isEmpty ? "—" : r.clientIP, mono: true)
                    if !r.remoteAddr.isEmpty && r.remoteAddr != r.clientIP { FactRow("audit.remote", r.remoteAddr, mono: true) }
                    FactRow("audit.code", r.action, mono: true)
                    if !r.details.isEmpty {
                        Text(r.details)
                            .font(.ubMono(12.5)).foregroundStyle(Theme.fg2).textSelection(.enabled)
                            .padding(12).frame(maxWidth: .infinity, alignment: .leading)
                            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.term))
                            .padding(.horizontal, 20).padding(.top, 10)
                    }
                }
            }
        } footer: {
            ShortButton(title: L("common.close")) { dismiss() }
        }
    }
}
