import LinagerKit
import SwiftUI

// Docker (docs/design/ios/manage.html, variant B): what can be updated first, then the containers and the images on one page.

private enum DockerSheet: Identifiable {
    case container(String)
    case image(String)
    case pull
    case job(StreamJob)

    var id: String {
        switch self {
        case .container(let i): "c:" + i
        case .image(let i): "i:" + i
        case .pull: "pull"
        case .job(let j): "job:" + j.id.uuidString
        }
    }
}

struct DockerSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @Environment(\.shellInsets) private var insets
    @State private var info: DockerInfo?
    @State private var failure: LinagerError?
    @State private var sheet: DockerSheet?
    @State private var checking = false
    @State private var checkedAt: Date?

    /// The ids of the images stand apart from the ids of the containers in the selection of the page.
    private static let imagePrefix = "img:"

    private var containers: [DockerContainer] { info?.containers ?? [] }
    private var images: [DockerImage] { info?.images ?? [] }
    private var updatable: [DockerContainer] { containers.filter(\.hasNewImage) }
    private var unused: [DockerImage] { images.filter { !$0.used } }

    var body: some View {
        SectionScroll(ready: info != nil, failure: failure, retry: load) {
            if let info {
                if !info.available {
                    EmptyNote(icon: "box", title: "srv.dock.none")
                } else {
                    updatesCard
                    BlockTitle(title: L("srv.dock.containers"))
                    if containers.isEmpty { Text("srv.dock.noContainers").font(.ub(14.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 8) }
                    ForEach(containers) { containerRow($0) }
                    if !images.isEmpty {
                        BlockTitle(title: L("srv.dock.images"), link: unused.isEmpty ? nil : L("srv.dock.prune")) { prune() }
                        ForEach(images) { imageRow($0) }
                    }
                    TopActions { PageButton(title: L("srv.dock.pull"), icon: "download") { selection.end(); sheet = .pull } }
                }
            }
        }
        .refreshing { await load() }
        .overlay(alignment: .bottom) { if selection.on { panel() } }
        .pageSheet($sheet, detents: { if case .pull = $0 { [.medium] } else { [.large] } }) { value in
            switch value {
            case .container(let id): containerSheet(id)
            case .image(let id): imageSheet(id)
            case .pull: DockerPullSheet { image in sheet = nil; later { sheet = .job(StreamJob(title: L("srv.dock.pull.title", image), stream: .dockerPull(image: image))) } }
            case .job(let job): StreamSheet(serverID: card.id, job: job) { Task { await load() } }
            }
        }
    }

    // MARK: the page

    private var updatesCard: some View {
        let n = updatable.count
        let checked = containers.contains { !$0.upd.isEmpty }
        let title = n > 0 ? L("srv.dock.upd.title", n) : L(checked ? "srv.dock.upd.none" : "srv.dock.upd.unknown")
        let sub = checkedAt.map { L("srv.dock.upd.checkedAt", Fmt.time($0)) } ?? L("srv.dock.upd.count", containers.count)
        return InfoCard(icon: n > 0 ? "download" : "box", title: title, sub: sub) {
            if n > 0 {
                VStack(alignment: .leading, spacing: 6) {
                    ForEach(updatable) { CardLine(icon: "box", text: "\($0.name) · \($0.image)") }
                }
            }
            HStack(spacing: 8) {
                PageButton(title: n > 0 ? "" : L("srv.dock.check"), icon: "rotate", busy: checking, fixed: n > 0) { Task { await check() } }
                    .accessibilityLabel(Text("srv.dock.check"))
                if n > 0 { PageButton(title: L("srv.dock.upd.all"), primary: true) { updateAll() } }
            }
        }
    }

    private func containerRow(_ c: DockerContainer) -> some View {
        SwipeRow(id: c.id) {
            Button { sheet = .container(c.id) } label: {
                ManageRecord(lead: { StateDot(color: c.isRunning ? Theme.ok : Theme.off) }, title: c.name, sub: c.image, third: detail(c)) {
                    if c.hasNewImage { TextBadge(text: L("srv.dock.newImage"), tone: .warn) }
                }
            }
            .buttonStyle(.plain)
        }
    }

    private func imageRow(_ image: DockerImage) -> some View {
        SwipeRow(id: Self.imagePrefix + image.id, swipes: !image.used) {
            Button { sheet = .image(image.id) } label: {
                HStack(spacing: 12) {
                    RecordSign(icon: "layers")
                    RecordLines(title: image.title, sub: image.used ? L("srv.dock.used") : L("srv.dock.unused"), mono: true)
                    Spacer(minLength: 8)
                    Text(sizeText(image.size)).font(.ub(14)).foregroundStyle(Theme.mute).monospacedDigit()
                }
                .padding(.horizontal, 12).padding(.vertical, 8)
                .frame(minHeight: 52)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
        }
    }

    private func detail(_ c: DockerContainer) -> String {
        var parts = [c.status]
        if c.isRunning {
            parts.append(String(format: "CPU %.1f%%", c.cpu))
            if c.memUsed > 0 { parts.append(Fmt.bytes(c.memUsed)) }
        }
        return parts.filter { !$0.isEmpty }.joined(separator: " · ")
    }

    // MARK: the panel

    private func panel() -> some View {
        let id = selection.ids.first ?? ""
        if id.hasPrefix(Self.imagePrefix) {
            let image = images.first { Self.imagePrefix + $0.id == id }
            return ActionPanel(main: [
                PanelAction(icon: "trash", title: L("srv.dock.removeImage"), destructive: true) { _ in selection.end(); if let image { askRemove(image) } },
                PanelAction(icon: "copy", title: L("ctx.copyName")) { _ in copy(image?.title ?? "") },
            ])
        }
        let c = containers.first { $0.id == id }
        let running = c?.isRunning ?? false
        func with(_ run: @escaping (DockerContainer) -> Void) -> ([String]) -> Void {
            { _ in
                selection.end()
                if let c { run(c) }
            }
        }
        var main = [
            PanelAction(icon: "update", title: L("srv.dock.update"), run: with { askUpdate($0) }),
            PanelAction(icon: "rotate", title: L("srv.svc.act.restart"), run: with { c in Task { await act(c, .restart) } }),
            PanelAction(icon: running ? "square" : "play", title: L(running ? "srv.svc.act.stop" : "srv.svc.act.start"), run: with { c in Task { await act(c, running ? .stop : .start) } }),
            PanelAction(icon: "lines", title: L("srv.dock.logs"), run: with { showLogs($0) }),
        ]
        main.append(PanelAction(icon: "trash", title: L("srv.dock.removeContainer"), destructive: true, run: with { askRemove($0) }))
        return ActionPanel(main: main, more: [
            PanelAction(icon: "eye", title: L((c?.ignored ?? false) ? "srv.dock.unignore" : "srv.dock.ignore"), run: with { c in Task { await ignore(c) } }),
            PanelAction(icon: "copy", title: L("ctx.copyName")) { _ in copy(c?.name ?? "") },
        ])
    }

    private func copy(_ text: String) {
        UIPasteboard.general.string = text
        selection.end()
        toaster.show(L("common.copied"))
    }

    // MARK: the sheets

    @ViewBuilder private func containerSheet(_ id: String) -> some View {
        if let c = containers.first(where: { $0.id == id }) {
            SheetFrame(title: c.name, subtitle: c.status) {
                VStack(alignment: .leading, spacing: 0) {
                    SheetFact(title: L("srv.dock.f.state"), value: L(c.isRunning ? "srv.dock.running" : "srv.dock.stopped"), badge: c.isRunning ? .ok : .mute)
                    SheetFact(title: L("srv.dock.f.image"), value: c.image, mono: true)
                    if !c.ports.isEmpty { SheetFact(title: L("srv.dock.f.ports"), value: c.ports.joined(separator: ", "), mono: true) }
                    if !c.project.isEmpty { SheetFact(title: L("srv.dock.f.project"), value: c.project) }
                    if c.isRunning {
                        SheetFact(title: L("srv.dock.f.cpu"), value: String(format: "%.1f%%", c.cpu))
                        if c.memUsed > 0 { SheetFact(title: L("srv.dock.f.mem"), value: Fmt.bytes(c.memUsed)) }
                    }
                    if c.hasNewImage { NoteBlock(tone: .warn, icon: "download", text: L("srv.dock.newImageNote")) }
                    VStack(spacing: 0) {
                        ActionRow(icon: "update", title: L("srv.dock.update"), sub: L("srv.dock.update.sub")) { sheet = nil; askUpdate(c, fromSheet: true) }
                        ActionRow(icon: "rotate", title: L("srv.svc.act.restart")) { sheet = nil; Task { await act(c, .restart) } }
                        ActionRow(icon: c.isRunning ? "square" : "play", title: L(c.isRunning ? "srv.svc.act.stop" : "srv.svc.act.start")) { sheet = nil; Task { await act(c, c.isRunning ? .stop : .start) } }
                        ActionRow(icon: "lines", title: L("srv.dock.logs")) { sheet = nil; later { showLogs(c) } }
                        ActionRow(icon: "eye", title: L(c.ignored ? "srv.dock.unignore" : "srv.dock.ignore")) { sheet = nil; Task { await ignore(c) } }
                        ActionRow(icon: "trash", title: L("srv.dock.removeContainer"), sub: L("srv.dock.removeContainer.sub"), danger: true) { sheet = nil; askRemove(c, fromSheet: true) }
                    }
                    .padding(.top, 8)
                }
            } footer: {
                ShortButton(title: L("common.close")) { sheet = nil }
            }
        }
    }

    @ViewBuilder private func imageSheet(_ id: String) -> some View {
        if let image = images.first(where: { $0.id == id }) {
            SheetFrame(title: image.title) {
                VStack(alignment: .leading, spacing: 0) {
                    SheetFact(title: L("srv.dock.f.size"), value: sizeText(image.size))
                    SheetFact(title: L("srv.dock.f.used"), value: L(image.used ? "common.yes" : "common.no"))
                    if image.repoTags.count > 1 { SheetFact(title: L("srv.dock.f.tags"), value: image.repoTags.joined(separator: "\n"), mono: true) }
                    if image.used {
                        NoteBlock(text: L("srv.dock.image.usedNote"))
                    } else {
                        ActionRow(icon: "trash", title: L("srv.dock.removeImage"), sub: L("srv.dock.removeImage.sub"), danger: true) { sheet = nil; askRemove(image, fromSheet: true) }
                            .padding(.top, 8)
                    }
                }
            } footer: {
                ShortButton(title: L("common.close")) { sheet = nil }
            }
        }
    }

    // MARK: what is asked first

    private func later(_ run: @escaping () -> Void) {
        Task {
            try? await Task.sleep(for: .milliseconds(380))
            run()
        }
    }

    private func ask(_ question: AdminAsk, fromSheet: Bool) {
        if fromSheet {
            askAfterSheet(pop, question)
        } else {
            pop.ask(question.title, message: question.message, button: question.button, destructive: question.destructive, action: question.run)
        }
    }

    private func askUpdate(_ c: DockerContainer, fromSheet: Bool = false) {
        ask(AdminAsk(title: L("srv.dock.update.ask", c.name), message: L("srv.dock.update.text"), button: L("srv.dock.update.go"), destructive: false) {
            sheet = .job(StreamJob(title: L("srv.dock.update.title", c.name), stream: .dockerUpdate(containers: [c.id], project: false)))
        }, fromSheet: fromSheet)
    }

    private func updateAll() {
        let list = updatable
        guard !list.isEmpty else { return }
        selection.end()
        let names = list.map(\.name).joined(separator: ", ")
        pop.ask(L("srv.dock.updateAll.ask", list.count), message: L("srv.dock.updateAll.text", names), button: L("srv.dock.upd.all"), destructive: false) {
            sheet = .job(StreamJob(title: L("srv.dock.updateAll.title"), stream: .dockerUpdate(containers: list.map(\.id), project: false)))
        }
    }

    private func showLogs(_ c: DockerContainer) {
        sheet = .job(StreamJob(title: L("srv.dock.logs.title", c.name), stream: .dockerLogs(container: c.id, project: false), isLog: true))
    }

    private func askRemove(_ c: DockerContainer, fromSheet: Bool = false) {
        ask(AdminAsk(title: L("srv.dock.confirmRemove", c.name), message: L("srv.dock.removeText"), button: L("srv.dock.remove")) { Task { await act(c, .remove) } }, fromSheet: fromSheet)
    }

    private func askRemove(_ image: DockerImage, fromSheet: Bool = false) {
        ask(AdminAsk(title: L("srv.dock.removeImage.ask"), message: L("srv.dock.removeImage.text", image.title, sizeText(image.size)), button: L("srv.dock.remove")) {
            Task {
                do {
                    try await remove(image)
                    toaster.show(L("srv.dock.removedImage"))
                } catch {
                    toaster.show(failText(error))
                }
                await load()
            }
        }, fromSheet: fromSheet)
    }

    /// Removes the images no container uses, one by one with the call that removes one: those Docker refuses stay.
    private func prune() {
        let list = unused
        guard !list.isEmpty else { return }
        selection.end()
        let size = sizeText(list.reduce(0) { $0 + $1.size })
        pop.ask(L("srv.dock.prune.ask"), message: L("srv.dock.prune.text", list.count, size), button: L("srv.dock.remove")) {
            Task {
                var failed = 0
                for image in list {
                    do { try await remove(image) } catch { failed += 1 }
                }
                toaster.show(failed == 0 ? L("srv.dock.prune.done", list.count) : L("srv.dock.prune.partly", list.count - failed, failed))
                await load()
            }
        }
    }

    // MARK: calls

    private func remove(_ image: DockerImage) async throws {
        try await model.serverDo(card.id, "DELETE", "docker/images/\(ServerJSON.escaped(image.id))")
    }

    private func act(_ c: DockerContainer, _ action: DockerAction) async {
        do {
            try await model.dockerAction(serverID: card.id, containerID: c.id, action: action)
            toaster.show(L("srv.dock.done", c.name))
        } catch {
            toaster.show(failText(error))
        }
        await load()
    }

    private func ignore(_ c: DockerContainer) async {
        struct Body: Encodable, Sendable { let name: String; let ignore: Bool }
        do {
            try await model.serverDo(card.id, "PUT", "docker-ignore", body: Body(name: c.name, ignore: !c.ignored))
            toaster.show(L("srv.dock.done", c.name))
        } catch {
            toaster.show(failText(error))
        }
        await load()
    }

    private func check() async {
        guard !checking else { return }
        checking = true
        defer { checking = false }
        do {
            let result = try await model.server(card.id, "POST", "docker/check", body: [String: String](), as: DockerCheckResult.self)
            checkedAt = Date()
            toaster.show(L("srv.dock.checked", result.new ?? 0))
        } catch {
            toaster.show(failText(error))
        }
        await load()
    }

    private func load() async {
        do {
            info = try await model.docker(serverID: card.id)
            failure = nil
        } catch {
            if info == nil { failure = pageFailure(error) }
        }
    }
}

/// The name of an image to pull.
private struct DockerPullSheet: View {
    let pull: (String) -> Void
    @State private var image = ""
    @Environment(\.dismiss) private var dismiss

    private var name: String { image.trimmingCharacters(in: .whitespaces) }
    private var valid: Bool { ServerStream.dockerPull(image: name).isValid }

    var body: some View {
        SheetFrame(title: L("srv.dock.pull")) {
            VStack(alignment: .leading, spacing: 0) {
                AdminField(title: L("srv.dock.pull.label"), text: $image, prompt: "nginx:1.27", mono: true)
                InlineError(text: name.isEmpty || valid ? nil : L("srv.dock.pull.bad"))
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("srv.dock.pull.do"), primary: true, enabled: valid) { pull(name) }
        }
    }
}
