import LinagerKit
import PhotosUI
import QuickLook
import SwiftUI
import UniformTypeIdentifiers

/// The files of a server: the way to the open folder as chips (a tap jumps to any folder on it), then the entries. The sort, the hidden files and the
/// places are in the menu; the last folder is remembered for the server. A tap on a file downloads it and shows it (Quick Look); a tap on a folder
/// goes into it. A swipe of an entry starts the select mode: rename, move, delete, copy, permissions, edit, share.
struct FilesSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @AppStorage("srv.files.sort") private var sort: FileSort = .name
    @AppStorage("srv.files.hidden") private var showHidden = false
    @AppStorage private var last: String
    @State private var folder: String
    @State private var query = ""
    @State private var list: FileList?
    @State private var failure: LinagerError?
    @State private var busy: String?
    @State private var preview: URL?
    @State private var sharing: ShareItem?
    @State private var editing: PathItem?
    @State private var permissions: PathItem?
    @State private var picking: Pick?
    @State private var asking: NameAsk?
    @State private var importing = false
    @State private var choosingPhotos = false
    @State private var photos: [PhotosPickerItem] = []
    @State private var transfer = Transfer()
    @State private var archiving = Archiving()

    struct ShareItem: Identifiable { let url: URL; var id: URL { url } }
    struct PathItem: Identifiable { let path: String; var id: String { path } }
    struct Pick: Identifiable { let entries: [FileEntry]; let move: Bool; var id: String { entries.map(\.id).joined() + (move ? "m" : "c") } }

    /// The progress of the uploads in flight: written from the callback of the session, so it lives on the main actor.
    @MainActor @Observable final class Transfer {
        var name: String?
        var fraction = 0.0
        var left = 0
    }

    /// The packing or unpacking in flight: one at a time, with a button that stops it.
    @MainActor @Observable final class Archiving {
        var text: String?
        var fraction = 0.0
        var task: Task<Void, Never>?
    }

    /// Places that are worth a jump.
    private static let places: [(String, String)] = [("/", "home"), ("/home", "user"), ("/etc", "gears"), ("/var/log", "lines"), ("/var/www", "globe"), ("/opt", "box"), ("/tmp", "clock")]
    private static let macPlaces: [(String, String)] = [("/", "home"), ("/Users", "user"), ("/Applications", "box"), ("/Library", "gears"), ("/var/log", "lines"), ("/tmp", "clock")]

    init(card: ServerCard) {
        self.card = card
        let key = "srv.files.last.\(card.id)"
        _last = AppStorage(wrappedValue: "/", key)
        _folder = State(initialValue: UserDefaults.standard.string(forKey: key) ?? "/")
    }

    var body: some View {
        let entries = list?.arranged(sort: sort, showHidden: showHidden, query: query) ?? []
        VStack(spacing: 6) {
            HStack(spacing: 0) {
                Crumbs(folder: folder) { go($0) }
                IconButton(icon: "plus", label: "srv.files.add") { addMenu() }
                IconButton(icon: "more", label: "common.more") { moreMenu() }.padding(.trailing, 4)
            }
            .padding(.top, 6)
            ScrollView {
                VStack(alignment: .leading, spacing: 0) {
                    InlineSearch(text: $query, prompt: "srv.files.search").padding(.bottom, 4)
                    if list != nil {
                        if entries.isEmpty {
                            EmptyNote(icon: query.isEmpty ? "folder" : "search", title: query.isEmpty ? "srv.files.empty" : "ui.noResults")
                        } else {
                            ForEach(entries) { e in
                                SwipeRow(id: e.name, multi: true) { row(e) }
                            }
                            let hidden = list?.hiddenCount(showHidden: showHidden) ?? 0
                            Text(hidden > 0 ? L("srv.files.countHidden", entries.count, hidden) : L("srv.files.count", entries.count))
                                .font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.top, 10)
                        }
                    } else if let failure {
                        EmptyNote(icon: "alert", title: failure == .accessDenied || failure == .noPermission ? "srv.files.denied" : "srv.files.failed", text: nil,
                                  action: ("common.retry", { Task { await load() } }))
                            .overlay(alignment: .bottom) { Text(failure.text()).font(.ub(13)).foregroundStyle(Theme.mute).padding(.horizontal, 30).offset(y: 60) }
                    } else {
                        ProgressView().tint(Theme.mute).frame(maxWidth: .infinity, minHeight: 100)
                    }
                }
                .padding(.bottom, selection.on ? 130 : 110)
            }
            .scrollIndicators(.hidden)
            .scrollDismissesKeyboard(.immediately)
            .refreshable { await load() }
        }
        .overlay(alignment: .bottom) {
            if selection.on {
                panel(entries)
            } else if let name = transfer.name {
                status(L(transfer.left > 1 ? "srv.files.uploadingMore" : "srv.files.uploading", name, transfer.left), progress: transfer.fraction)
            } else if let text = archiving.text {
                status(text, progress: archiving.fraction) { archiving.task?.cancel() }
            } else if let busy {
                status(L("srv.files.loading", busy), progress: nil)
            }
        }
        .onChange(of: folder) { _, now in
            last = now
            list = nil
            failure = nil
            query = ""
        }
        .task(id: folder) {
            // the folder is read again every 15 seconds while it is on the screen (a file that appears, one that goes)
            while !Task.isCancelled {
                await load()
                try? await Task.sleep(for: .seconds(15))
            }
        }
        .quickLookPreview($preview)
        .sheet(item: $sharing) { ShareSheet(url: $0.url) }
        .fullScreenCover(item: $editing) { item in FileEditorSheet(card: card, path: item.path) { Task { await load() } } }
        .sheet(item: $permissions) { item in FilePermissionsSheet(card: card, path: item.path) { Task { await load() } } }
        .sheet(item: $picking) { pick in
            FolderPickerSheet(card: card, subject: pick.entries.count == 1 ? pick.entries[0].name : L("srv.files.nItems", pick.entries.count), move: pick.move, start: folder) { dir in
                Task { for e in pick.entries { await transferEntry(e, to: dir, move: pick.move, mode: .fail) } }
            }
        }
        .sheet(item: $asking) { a in NameSheet(ask: a) { name in Task { await submit(a, name) } } }
        .fileImporter(isPresented: $importing, allowedContentTypes: [.item], allowsMultipleSelection: true) { result in
            if case .success(let urls) = result { Task { await upload(urls, scoped: true) } }
        }
        .photosPicker(isPresented: $choosingPhotos, selection: $photos, matching: .any(of: [.images, .videos]))
        .onChange(of: photos) { _, items in
            guard !items.isEmpty else { return }
            photos = []
            Task { await uploadPhotos(items) }
        }
    }

    // MARK: rows

    private func row(_ e: FileEntry) -> some View {
        Button {
            if e.isFolder {
                go(FilePath.child(folder, e.name))
            } else if e.isEditable {
                // a file that can be text opens in the editor at once; an archive, a picture, a program is downloaded and shown instead
                editing = PathItem(path: FilePath.child(folder, e.name))
            } else {
                Task { await open(e, share: false) }
            }
        } label: {
            HStack(spacing: 12) {
                Icon(icon(e), 22).foregroundStyle(e.isFolder ? Theme.accentT : Theme.mute).frame(width: 28)
                RecordLines(title: e.name, sub: meta(e))
                Spacer(minLength: 8)
                if e.isFolder { Icon("right", 16).foregroundStyle(Theme.mute) }
            }
            .padding(.horizontal, 12).padding(.vertical, 8)
            .frame(minHeight: 52)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(busy != nil)
    }

    private func icon(_ e: FileEntry) -> String {
        switch e.kind {
        case .dir: return "folder"
        case .link: return "share"
        case .other: return "info"
        case .file:
            switch (e.name as NSString).pathExtension.lowercased() {
            case "sh", "bash", "py", "js", "ts", "go", "rb", "pl", "php": return "terminal"
            case "conf", "cfg", "ini", "yml", "yaml", "json", "toml", "env", "service", "timer": return "gears"
            case "log", "txt", "md": return "lines"
            default: return "file"
            }
        }
    }

    private func meta(_ e: FileEntry) -> String {
        var parts: [String] = []
        if e.kind == .file { parts.append(Fmt.bytes(e.size)) }
        if e.kind == .link, let t = e.linkTarget { parts.append("→ " + t) }
        if e.mtime > 0 { parts.append(Fmt.shortDate(Date(timeIntervalSince1970: TimeInterval(e.mtime)))) }
        return parts.joined(separator: " · ")
    }

    private func status(_ text: String, progress: Double?, stop: (() -> Void)? = nil) -> some View {
        HStack(spacing: 10) {
            if let progress { ProgressView(value: progress).tint(Theme.accent).frame(width: 24) } else { ProgressView().tint(Theme.mute) }
            Text(text).font(.ub(14)).foregroundStyle(Theme.fg).lineLimit(1)
            if let stop { IconButton(icon: "x", label: "common.cancel", action: stop) }
        }
        .padding(.horizontal, 16).padding(.vertical, 10)
        .background(Capsule(style: .continuous).fill(Theme.pop))
        .overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .shadow(color: Theme.shadow, radius: 14, y: 8)
        .padding(.bottom, 24)
    }

    // MARK: menus

    private func addMenu() {
        pop.show(.topTrailing, width: 280) {
            PopRow(icon: "filenew", title: L("srv.files.newFile")) { asking = .file }
            PopRow(icon: "foldernew", title: L("srv.files.newFolder")) { asking = .folder }
            PopGap()
            PopRow(icon: "upload", title: L("srv.files.uploadFiles")) { importing = true }
            PopRow(icon: "download", title: L("srv.files.uploadPhotos")) { choosingPhotos = true }
        }
    }

    private func moreMenu() {
        pop.show(.topTrailing, width: 280) {
            PopRow(icon: "lines", title: L("srv.files.sort.name"), checked: sort == .name) { sort = .name }
            PopRow(icon: "clock", title: L("srv.files.sort.date"), checked: sort == .date) { sort = .date }
            PopRow(icon: "disk", title: L("srv.files.sort.size"), checked: sort == .size) { sort = .size }
            PopGap()
            PopRow(icon: "eye", title: L("srv.files.hidden"), checked: showHidden) { showHidden.toggle() }
            PopRow(icon: "star", title: L("srv.files.places")) { placesMenu() }
            PopRow(icon: "copy", title: L("srv.files.copyPath")) {
                UIPasteboard.general.string = folder
                toaster.show(L("srv.files.copied"))
            }
            PopRow(icon: "rotate", title: L("dash.menu.refresh")) { Task { await load() } }
        }
    }

    private func placesMenu() {
        pop.show(.topTrailing, width: 280) {
            ForEach(isMac(card.os) ? Self.macPlaces : Self.places, id: \.0) { p in PopRow(icon: p.1, title: p.0) { go(p.0) } }
        }
    }

    // MARK: the panel

    private func panel(_ entries: [FileEntry]) -> some View {
        func picked(_ ids: [String]) -> [FileEntry] { entries.filter { ids.contains($0.name) } }
        func finish() { selection.end() }
        let rename = PanelAction(icon: "pencil", title: L("srv.files.rename"), single: true) { ids in
            guard let e = picked(ids).first else { return }
            finish()
            asking = .rename(e)
        }
        let move = PanelAction(icon: "arrowr", title: L("srv.files.moveTo")) { ids in
            let list = picked(ids)
            finish()
            picking = Pick(entries: list, move: true)
        }
        let delete = PanelAction(icon: "trash", title: L("srv.files.delete"), destructive: true) { ids in
            let list = picked(ids)
            guard !list.isEmpty else { return }
            finish()
            let title = list.count == 1 ? L(list[0].isFolder ? "srv.files.deleteFolder.title" : "srv.files.delete.title", list[0].name) : L("srv.files.deleteMany.title", list.count)
            pop.ask(title, message: L(list.contains { $0.isFolder } ? "srv.files.deleteFolder.text" : "srv.files.delete.text"), button: L("srv.files.delete")) { Task { await remove(list) } }
        }
        let copyTo = PanelAction(icon: "copy", title: L("srv.files.copyTo")) { ids in
            let list = picked(ids)
            finish()
            picking = Pick(entries: list, move: false)
        }
        let perms = PanelAction(icon: "lock", title: L("srv.files.permissions"), single: true) { ids in
            guard let e = picked(ids).first else { return }
            finish()
            permissions = PathItem(path: FilePath.child(folder, e.name))
        }
        let edit = PanelAction(icon: "pencil", title: L("srv.files.edit"), single: true) { ids in
            guard let e = picked(ids).first, e.isEditable else { return }
            finish()
            editing = PathItem(path: FilePath.child(folder, e.name))
        }
        let share = PanelAction(icon: "share", title: L("srv.files.share"), single: true) { ids in
            guard let e = picked(ids).first, !e.isFolder else { return }
            finish()
            Task { await open(e, share: true) }
        }
        let path = PanelAction(icon: "copy", title: L("srv.files.copyPath")) { ids in
            UIPasteboard.general.string = picked(ids).map { FilePath.child(folder, $0.name) }.joined(separator: "\n")
            finish()
            toaster.show(L("srv.files.copied"))
        }
        let compress = PanelAction(icon: "box", title: L("srv.files.zip.compress")) { ids in
            let list = picked(ids).filter { $0.kind == .file || $0.kind == .dir }
            guard !list.isEmpty, archiving.text == nil else { return }
            finish()
            let taken = (self.list?.arranged(sort: sort, showHidden: true, query: "") ?? []).map(\.name)
            asking = .zip(list, offered: Zip.offered(list.map { ($0.name, $0.isFolder) }, in: folder, taken: taken))
        }
        // "Extract" is there only for one zip archive; it opens a menu of its own: here, or into a folder
        var archive: [PanelAction] = [compress]
        if selection.ids.count == 1, let one = picked(selection.ids).first, one.kind == .file, Zip.isArchive(one.name) {
            archive.append(PanelAction(icon: "folder", title: L("srv.files.zip.extract"), single: true) { _ in
                finish()
                extractMenu(one)
            })
        }
        // icons only: the words took too much of the width (the names are read by VoiceOver)
        return ActionPanel(main: [], icons: [rename, move, delete], more: [copyTo] + archive + [perms, edit, share, path])
    }

    // MARK: actions

    private func go(_ path: String) { withAnimation(Theme.quick) { folder = path } }

    private func load() async {
        do {
            list = try await model.files(serverID: card.id, path: folder)
            failure = nil
        } catch let e as LinagerError {
            if list == nil { failure = e }
        } catch {
            if list == nil { failure = .unreachable(error.localizedDescription) }
        }
    }

    /// Downloads a file, then shows it or hands it to the share sheet.
    private func open(_ e: FileEntry, share: Bool) async {
        guard busy == nil else { return }
        busy = e.name
        defer { busy = nil }
        do {
            let url = try await model.downloadFile(serverID: card.id, path: FilePath.child(folder, e.name))
            if share { sharing = ShareItem(url: url) } else { preview = url }
        } catch {
            toaster.show(failText(error))
        }
    }

    /// Runs a change on the server, then reads the folder again. Says why it failed; true when it went through.
    @discardableResult private func perform(_ work: () async throws -> Void) async -> Bool {
        do {
            try await work()
            await load()
            return true
        } catch {
            toaster.show(failText(error))
        }
        return false
    }

    private func submit(_ a: NameAsk, _ name: String) async {
        let sid = card.id
        switch a {
        case .file:
            let path = FilePath.child(folder, name)
            if await perform({ try await model.createFile(serverID: sid, path: path) }) { editing = PathItem(path: path) }
        case .folder:
            await perform { try await model.createFolder(serverID: sid, path: FilePath.child(folder, name)) }
        case .rename(let e):
            guard name != e.name else { return }
            await perform { try await model.renameEntry(serverID: sid, path: FilePath.child(folder, e.name), name: name) }
        case .zip(let list, _):
            compress(list, as: Zip.withExtension(name))
        }
    }

    private func remove(_ list: [FileEntry]) async {
        let sid = card.id
        for e in list {
            await perform { try await model.deleteEntry(serverID: sid, path: FilePath.child(folder, e.name)) }
        }
    }

    /// Copies or moves into a folder. A name that is taken there is asked about: both stay, or the old one is replaced.
    private func transferEntry(_ e: FileEntry, to dir: String, move: Bool, mode: TransferMode) async {
        let sid = card.id
        do {
            try await model.transferEntry(serverID: sid, path: FilePath.child(folder, e.name), to: dir, move: move, mode: mode)
            await load()
            toaster.show(L(move ? "srv.files.moved" : "srv.files.copiedTo", dir))
        } catch LinagerError.exists {
            pop.show(.center, width: 300) {
                VStack(alignment: .leading, spacing: 6) {
                    Text(L("srv.files.clash.title", e.name)).font(.ub(18, .bold)).foregroundStyle(Theme.fg)
                    Text("srv.files.clash.text").font(.ub(14)).foregroundStyle(Theme.mute)
                }
                .padding(.horizontal, 14).padding(.top, 8).padding(.bottom, 10).frame(maxWidth: .infinity, alignment: .leading)
                PopRow(icon: "copy", title: L("srv.files.clash.keep")) { Task { await transferEntry(e, to: dir, move: move, mode: .keep) } }
                PopRow(icon: "alert", title: L("srv.files.clash.replace"), destructive: true) { Task { await transferEntry(e, to: dir, move: move, mode: .overwrite) } }
                PopRow(icon: "x", title: L("common.cancel")) {}
            }
        } catch {
            toaster.show(failText(error))
        }
    }

    // MARK: zip

    private func extractMenu(_ e: FileEntry) {
        // the menu of "more" closes first, then this one opens
        Task {
            pop.show(.bottomTrailing, width: 280, bottomInset: 90) {
                PopRow(icon: "folder", title: L("srv.files.zip.here")) { extract(e, in: folder, into: .here, mode: .fail) }
                PopRow(icon: "foldernew", title: L("srv.files.zip.to", Zip.folder(of: e.name))) { extract(e, in: folder, into: .folder, mode: .fail) }
            }
        }
    }

    private func compress(_ list: [FileEntry], as name: String) {
        let sid = card.id
        let dir = folder
        runZip(L("srv.files.zip.packing", name)) { progress in
            let result = try await model.compressEntries(serverID: sid, dir: dir, names: list.map(\.name), name: name, progress: progress)
            return L("srv.files.zip.packed", result.name ?? name) + skippedText(result)
        } taken: {
            toaster.show(L("srv.files.zip.exists"))
        }
    }

    private func extract(_ e: FileEntry, in dir: String, into: ExtractInto, mode: ExtractMode) {
        let sid = card.id
        let path = FilePath.child(dir, e.name)
        runZip(L("srv.files.zip.unpacking", e.name)) { progress in
            let result = try await model.extractArchive(serverID: sid, path: path, into: into, mode: mode, progress: progress)
            let done = result.name.map { L("srv.files.zip.unpackedTo", $0) } ?? L("srv.files.zip.unpacked", e.name)
            return done + skippedText(result)
        } taken: {
            // something of the archive is already in the folder: nothing was written yet
            pop.show(.center, width: 300) {
                VStack(alignment: .leading, spacing: 6) {
                    Text("srv.files.zip.clash.title").font(.ub(18, .bold)).foregroundStyle(Theme.fg)
                    Text("srv.files.zip.clash.text").font(.ub(14)).foregroundStyle(Theme.mute)
                }
                .padding(.horizontal, 14).padding(.top, 8).padding(.bottom, 10).frame(maxWidth: .infinity, alignment: .leading)
                PopRow(icon: "arrowr", title: L("srv.files.zip.clash.skip")) { extract(e, in: dir, into: into, mode: .skip) }
                PopRow(icon: "copy", title: L("srv.files.clash.keep")) { extract(e, in: dir, into: into, mode: .keep) }
                PopRow(icon: "alert", title: L("srv.files.clash.replace"), destructive: true) { extract(e, in: dir, into: into, mode: .replace) }
                PopRow(icon: "x", title: L("common.cancel")) {}
            }
        }
    }

    private func skippedText(_ r: ArchiveResult) -> String { r.skipped > 0 ? " · " + L("srv.files.zip.skipped", r.skipped) : "" }

    /// Runs one packing or unpacking with its progress; `work` answers what to say at the end.
    private func runZip(_ text: String, _ work: @escaping (@escaping @Sendable (Double) -> Void) async throws -> String, taken: @escaping () -> Void) {
        guard archiving.text == nil else { return }
        let box = archiving
        box.text = text
        box.fraction = 0
        box.task = Task {
            var said: String?
            var clash = false
            do {
                said = try await work { p in Task { @MainActor in box.fraction = p } }
            } catch is CancellationError {
                said = L("srv.files.zip.cancelled")
            } catch LinagerError.exists {
                clash = true
            } catch {
                said = zipFailText(error)
            }
            box.text = nil
            box.task = nil
            await load()
            if clash { taken() }
            if let said { toaster.show(said) }
        }
    }

    private func zipFailText(_ error: Error) -> String {
        guard case .server(let status, let message) = error as? LinagerError else { return failText(error) }
        // an agent without these commands says "module disabled"; an older server has no such address at all
        if status == 501 || status == 404 { return L("srv.files.zip.err.update") }
        let keys = ["not enough disk space": "space", "not a zip archive": "notZip", "archive is damaged": "damaged", "archive is encrypted": "encrypted",
                    "unsupported compression method": "method", "unsafe path in the archive": "unsafe"]
        return keys[message].map { L("srv.files.zip.err." + $0) } ?? failText(error)
    }

    /// Sends files of the phone one after another into this folder. `scoped`: they come from the Files app and need access to be opened.
    private func upload(_ urls: [URL], scoped: Bool) async {
        let sid = card.id
        let dir = folder
        let box = transfer
        var failed: String?
        for (i, url) in urls.enumerated() {
            let access = scoped && url.startAccessingSecurityScopedResource()
            defer { if access { url.stopAccessingSecurityScopedResource() } }
            box.name = url.lastPathComponent
            box.fraction = 0
            box.left = urls.count - i
            do {
                try await model.uploadFile(serverID: sid, to: FilePath.child(dir, url.lastPathComponent), from: url) { p in
                    Task { @MainActor in box.fraction = p }
                }
            } catch let e as LinagerError {
                failed = e == .exists ? L("srv.files.uploadExists", url.lastPathComponent) : e.text()
            } catch {
                failed = error.localizedDescription
            }
        }
        box.name = nil
        await load()
        toaster.show(failed ?? L("srv.files.uploaded", urls.count))
    }

    private func uploadPhotos(_ items: [PhotosPickerItem]) async {
        var files: [URL] = []
        for item in items {
            if let f = try? await item.loadTransferable(type: PickedFile.self) { files.append(f.url) }
        }
        guard !files.isEmpty else { toaster.show(L("srv.files.photoFailed")); return }
        await upload(files, scoped: false)
        for f in files { try? FileManager.default.removeItem(at: f.deletingLastPathComponent()) }
    }
}

/// The system share sheet for a file.
struct ShareSheet: UIViewControllerRepresentable {
    let url: URL

    func makeUIViewController(context: Context) -> UIActivityViewController { UIActivityViewController(activityItems: [url], applicationActivities: nil) }
    func updateUIViewController(_ controller: UIActivityViewController, context: Context) {}
}

/// A photo or a video chosen in the library, copied to a file of its own (the name keeps the extension: the server shows the kind by it).
struct PickedFile: Transferable {
    let url: URL

    static var transferRepresentation: some TransferRepresentation {
        FileRepresentation(importedContentType: .item) { received in
            let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
            try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
            let dest = dir.appendingPathComponent(received.file.lastPathComponent)
            try FileManager.default.copyItem(at: received.file, to: dest)
            return PickedFile(url: dest)
        }
    }
}
