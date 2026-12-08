import LinagerKit
import SwiftUI

// The sheets of the files of a server: a name to type, the text editor, the permissions, the choice of a folder.

/// The head of a sheet: the title, a button to close it, and a main button at the right when the sheet has one.
struct SheetHead: View {
    let title: String
    var subtitle: String?
    var action: (String, Bool, () -> Void)?
    let close: () -> Void

    var body: some View {
        HStack(spacing: 10) {
            IconButton(icon: "x", label: "common.close", action: close)
            VStack(alignment: .leading, spacing: 0) {
                Text(title).font(.ub(18, .bold, relativeTo: .headline)).foregroundStyle(Theme.fg).lineLimit(1).truncationMode(.middle)
                if let subtitle { Text(subtitle).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1) }
            }
            Spacer(minLength: 8)
            if let action {
                Button(action: action.2) {
                    Text(action.0).font(.ub(15.5, .medium)).foregroundStyle(action.1 ? Theme.onAccent : Theme.mute)
                        .padding(.horizontal, 18).frame(height: 40)
                        .background(Capsule(style: .continuous).fill(action.1 ? Theme.accent : Theme.chip))
                }
                .buttonStyle(.plain)
                .disabled(!action.1)
            }
        }
        .padding(.horizontal, 10).padding(.top, 10).padding(.bottom, 6)
    }
}

// MARK: a name

/// What the name is for.
enum NameAsk: Identifiable {
    case file, folder, rename(FileEntry)
    /// A new zip archive of these entries, with the name that is offered.
    case zip([FileEntry], offered: String)

    var id: String {
        switch self {
        case .file: "file"
        case .folder: "folder"
        case .rename(let e): "rename:" + e.name
        case .zip(let list, _): "zip:" + list.map(\.name).joined(separator: "/")
        }
    }
}

/// A sheet with one field: the name of a new file or folder, or the new name of an entry.
struct NameSheet: View {
    let ask: NameAsk
    let go: (String) -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var text = ""
    @FocusState private var focused: Bool

    private var title: String {
        switch ask {
        case .file: L("srv.files.newFile")
        case .folder: L("srv.files.newFolder")
        case .rename(let e): L("srv.files.rename.title", e.name)
        case .zip: L("srv.files.zip.compress")
        }
    }

    private var button: String {
        if case .rename = ask { return L("srv.files.rename") }
        if case .zip = ask { return L("srv.files.zip.pack") }
        return L("srv.files.create")
    }

    private var valid: Bool {
        let n = text.trimmingCharacters(in: .whitespaces)
        return !n.isEmpty && !n.contains("/") && n != "." && n != ".."
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            SheetHead(title: title, close: { dismiss() })
            InputField(title: "srv.files.name", text: $text, submit: submit, submitLabel: .done).focused($focused).padding(.horizontal, 20)
            PrimaryButton(title: LocalizedStringKey(button), enabled: valid, action: submit).padding(.horizontal, 20)
            Spacer(minLength: 0)
        }
        .background(Theme.bg.ignoresSafeArea())
        .presentationDetents([.height(250)])
        .presentationCornerRadius(30)
        .onAppear {
            if case .rename(let e) = ask { text = e.name }
            if case .zip(_, let offered) = ask { text = offered }
            focused = true
        }
    }

    private func submit() {
        guard valid else { return }
        dismiss()
        go(text.trimmingCharacters(in: .whitespaces))
    }
}

// MARK: the editor

/// The text editor of a file of the server. The file is read with the time of its version; the save sends that time back, so a file that was
/// changed meanwhile (by someone, by a program) is not wiped silently: the editor asks what to do. The server takes texts up to 1 MB.
struct FileEditorSheet: View {
    let card: ServerCard
    let path: String
    let saved: () -> Void

    var body: some View { FileEditorContent(card: card, path: path, saved: saved).popHost() }
}

private struct FileEditorContent: View {
    let card: ServerCard
    let path: String
    let saved: () -> Void
    @Environment(AppModel.self) private var model
    @Environment(PopCenter.self) private var pop
    @Environment(\.dismiss) private var dismiss
    @State private var text = ""
    @State private var original = ""
    @State private var mtime: Int64 = 0
    @State private var loaded = false
    @State private var failure: LinagerError?
    @State private var saving = false
    @State private var note: String?
    @State private var editor = CodeEditorProxy()
    @AppStorage("editor.wrap") private var wrap = true

    private var name: String { (path as NSString).lastPathComponent }
    private var dirty: Bool { loaded && text != original }

    var body: some View {
        VStack(spacing: 0) {
            SheetHead(title: name, subtitle: (path as NSString).deletingLastPathComponent, action: (L("common.save"), dirty && !saving, { Task { await save(over: false) } }), close: closeTapped)
            content
        }
        .background(Theme.bg.ignoresSafeArea())
        .interactiveDismissDisabled(dirty)
        .task { await load() }
    }

    private func closeTapped() {
        if dirty {
            pop.ask(L("srv.edit.discard.title"), message: L("srv.edit.discard.text"), button: L("srv.edit.discard")) { dismiss() }
        } else {
            dismiss()
        }
    }

    @ViewBuilder private var content: some View {
        if loaded {
            VStack(spacing: 0) {
                CodeEditor(text: $text, language: Highlight.language(for: path), wrap: wrap, proxy: editor)
                    .background(Theme.term)
                    .overlay(alignment: .bottom) {
                        if let note {
                            Text(note).font(.ub(13.5)).foregroundStyle(Theme.bg).padding(.horizontal, 16).padding(.vertical, 10)
                                .background(Capsule(style: .continuous).fill(Theme.fg)).padding(.bottom, 14)
                                .transition(.opacity)
                        }
                    }
                bar
            }
        } else if let failure {
            if failure == .notText || failure == .tooLarge {
                EmptyNote(icon: "file", title: LocalizedStringKey(title(failure)))
            } else {
                EmptyNote(icon: "alert", title: LocalizedStringKey(title(failure)), action: ("common.retry", reload))
            }
        } else {
            ProgressView().tint(Theme.mute).frame(maxWidth: .infinity, maxHeight: .infinity)
        }
    }

    /// Under the text: a tab, the number of lines, the wrapping of long lines, hiding the keyboard.
    private var bar: some View {
        HStack(spacing: 8) {
            Button { editor.insertTab() } label: { Icon("arrowr", 20).frame(width: 44, height: 44).contentShape(Rectangle()) }
                .accessibilityLabel(Text("srv.edit.tab"))
            Text(L("srv.edit.lines", text.split(separator: "\n", omittingEmptySubsequences: false).count)).font(.ub(12)).foregroundStyle(Theme.mute)
                .lineLimit(1).frame(maxWidth: .infinity)
            Button { wrap.toggle() } label: {
                Text("srv.edit.wrap").font(.ub(13.5)).foregroundStyle(wrap ? Theme.accentT : Theme.chipFg).lineLimit(1)
                    .padding(.horizontal, 13).frame(height: 34)
                    .background(Capsule(style: .continuous).fill(wrap ? Theme.accentSoft : Theme.chip))
            }
            .accessibilityAddTraits(wrap ? .isSelected : [])
            Button { editor.hideKeyboard() } label: { Icon("down", 20).frame(width: 44, height: 44).contentShape(Rectangle()) }
                .accessibilityLabel(Text("srv.edit.hideKeyboard"))
        }
        .buttonStyle(.plain)
        .foregroundStyle(Theme.fg)
        .padding(.horizontal, 8)
        .background(Theme.bg)
    }

    private func reload() { Task { await load() } }

    private func title(_ e: LinagerError) -> String {
        switch e {
        case .notText: "srv.edit.notText"
        case .tooLarge: "srv.edit.tooLarge"
        default: "srv.files.failed"
        }
    }

    private func load() async {
        failure = nil
        do {
            let f = try await model.fileContent(serverID: card.id, path: path)
            text = f.content
            original = f.content
            mtime = f.mtime
            loaded = true
        } catch let e as LinagerError {
            failure = e
        } catch {
            failure = .unreachable(error.localizedDescription)
        }
    }

    /// Saves. `over`: the file changed on the server and the person chose to overwrite it: the newest version is read first, only for its time.
    private func save(over: Bool) async {
        guard !saving else { return }
        saving = true
        defer { saving = false }
        do {
            var version = mtime
            if over { version = try await model.fileContent(serverID: card.id, path: path).mtime }
            mtime = try await model.saveFile(serverID: card.id, path: path, content: text, mtime: version)
            original = text
            saved()
            flash(L("srv.edit.saved"))
        } catch LinagerError.fileChanged {
            pop.ask(L("srv.edit.conflict.title"), message: L("srv.edit.conflict.text"), button: L("srv.edit.overwrite")) { Task { await save(over: true) } }
        } catch {
            flash(failText(error))
        }
    }

    private func flash(_ s: String) {
        withAnimation { note = s }
        Task {
            try? await Task.sleep(for: .seconds(2))
            if note == s { withAnimation { note = nil } }
        }
    }
}

// MARK: permissions

/// Permissions and owner of one entry: the nine bits as a grid (who × read, write, execute), the special bits, the octal number, the owner and
/// the group. A system folder (`protected`) is shown but not changed. A change that sets a special bit is asked about first.
struct FilePermissionsSheet: View {
    let card: ServerCard
    let path: String
    let done: () -> Void

    var body: some View { FilePermissionsContent(card: card, path: path, done: done).popHost() }
}

private struct FilePermissionsContent: View {
    let card: ServerCard
    let path: String
    let done: () -> Void
    @Environment(AppModel.self) private var model
    @Environment(PopCenter.self) private var pop
    @Environment(\.dismiss) private var dismiss
    @State private var stat: FileStat?
    @State private var failure: LinagerError?
    @State private var mode = FileMode()
    @State private var owner = ""
    @State private var group = ""
    @State private var recursive = false
    @State private var octal = ""
    @State private var saving = false
    @State private var note: String?

    private var name: String { (path as NSString).lastPathComponent }
    private var changedMode: Bool { stat.flatMap { FileMode(octal: $0.mode) }.map { $0 != mode } ?? false }
    private var changedOwner: Bool { stat.map { $0.owner != owner || $0.group != group } ?? false }
    private var canApply: Bool { stat?.protected == false && (changedMode || changedOwner || (recursive && stat?.isFolder == true)) && !saving && !owner.isEmpty && !group.isEmpty }

    var body: some View {
        VStack(spacing: 0) {
            SheetHead(title: L("srv.perm.title"), subtitle: name, action: (L("srv.perm.apply"), canApply, tapApply), close: { dismiss() })
            if let stat {
                ScrollView { form(stat).padding(.bottom, 30) }.scrollIndicators(.hidden).scrollDismissesKeyboard(.interactively)
            } else if let failure {
                EmptyNote(icon: "alert", title: "srv.files.failed", action: ("common.retry", { Task { await load() } }))
                    .overlay(alignment: .bottom) { Text(failure.text()).font(.ub(13)).foregroundStyle(Theme.mute).padding().offset(y: 60) }
                Spacer()
            } else {
                ProgressView().tint(Theme.mute).frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        .background(Theme.bg.ignoresSafeArea())
        .presentationDetents([.large])
        .task { await load() }
    }

    private func tapApply() {
        if mode.isDangerous && changedMode {
            pop.ask(L("srv.perm.danger.title"), message: L("srv.perm.danger.text", mode.octal), button: L("srv.perm.apply")) { Task { await apply() } }
        } else {
            Task { await apply() }
        }
    }

    private func form(_ s: FileStat) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            FactRow("srv.perm.current", s.modeStr, mono: true)
            if s.protected { FormNote(text: L("srv.perm.protected"), tone: .warn).padding(.horizontal, 20).padding(.vertical, 6) }
            PageBlock("srv.perm.access") {
                Grid(horizontalSpacing: 0, verticalSpacing: 4) {
                    GridRow {
                        Color.clear.frame(height: 1)
                        ForEach(FileMode.What.allCases, id: \.rawValue) { w in
                            Text(whatTitle(w)).font(.ub(12.5, .medium)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity)
                        }
                    }
                    ForEach(FileMode.Who.allCases, id: \.rawValue) { who in
                        GridRow {
                            Text(whoTitle(who)).font(.ub(15)).foregroundStyle(Theme.fg).frame(maxWidth: .infinity, alignment: .leading)
                            ForEach(FileMode.What.allCases, id: \.rawValue) { w in
                                let b = bit(w, who)
                                Button { b.wrappedValue.toggle() } label: { PillSwitch(isOn: b.wrappedValue).frame(maxWidth: .infinity, minHeight: 40) }.buttonStyle(.plain)
                            }
                        }
                    }
                }
                .padding(.horizontal, 20)
                .disabled(s.protected)
            }
            PageBlock("srv.perm.special") {
                switchRow("srv.perm.setuid", special(.setuid))
                switchRow("srv.perm.setgid", special(.setgid))
                switchRow("srv.perm.sticky", special(.sticky))
                Text("srv.perm.specialHint").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.top, 4)
            }
            .disabled(s.protected)
            PageBlock("srv.perm.octal") {
                InputField(title: "0644", text: $octal, mono: true, keyboard: .numberPad).padding(.horizontal, 20)
                    .onChange(of: octal) { _, v in if let m = FileMode(octal: v), m != mode, v.count >= 3 { mode = m } }
                FactRow("srv.perm.symbolic", mode.symbolic, mono: true)
            }
            .disabled(s.protected)
            PageBlock("srv.perm.ownership") {
                VStack(spacing: 10) {
                    InputField(title: "srv.perm.owner", text: $owner)
                    InputField(title: "srv.perm.group", text: $group)
                }
                .padding(.horizontal, 20)
            }
            .disabled(s.protected)
            if s.isFolder && !s.protected {
                switchRow("srv.perm.recursive", $recursive).padding(.top, 10)
                Text("srv.perm.recursiveHint").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20)
            }
            if let note { FormNote(text: note).padding(20) }
        }
        .onChange(of: mode) { _, m in if FileMode(octal: octal) != m { octal = m.octal } }
    }

    private func switchRow(_ title: LocalizedStringKey, _ b: Binding<Bool>) -> some View {
        ToggleRow(title: title, isOn: b)
    }

    private func bit(_ w: FileMode.What, _ who: FileMode.Who) -> Binding<Bool> {
        Binding(get: { mode.has(w, for: who) }, set: { mode.set(w, for: who, $0) })
    }

    private func special(_ s: FileMode.Special) -> Binding<Bool> {
        Binding(get: { mode.has(s) }, set: { mode.set(s, $0) })
    }

    private func whoTitle(_ w: FileMode.Who) -> String {
        switch w {
        case .owner: L("srv.perm.owner")
        case .group: L("srv.perm.group")
        case .others: L("srv.perm.others")
        }
    }

    private func whatTitle(_ w: FileMode.What) -> String {
        switch w {
        case .read: L("srv.perm.read")
        case .write: L("srv.perm.write")
        case .execute: L("srv.perm.exec")
        }
    }

    private func load() async {
        failure = nil
        do {
            let s = try await model.stat(serverID: card.id, path: path)
            stat = s
            mode = FileMode(octal: s.mode) ?? FileMode()
            octal = mode.octal
            owner = s.owner
            group = s.group
        } catch let e as LinagerError {
            failure = e
        } catch {
            failure = .unreachable(error.localizedDescription)
        }
    }

    private func apply() async {
        guard let s = stat, !saving else { return }
        saving = true
        note = nil
        defer { saving = false }
        do {
            let all = recursive && s.isFolder
            if changedMode || all { try await model.setPermissions(serverID: card.id, path: path, mode: mode.octal, recursive: all) }
            if changedOwner || all { try await model.setOwner(serverID: card.id, path: path, owner: owner, group: group, recursive: all) }
            done()
            dismiss()
        } catch {
            note = failText(error)
        }
    }
}

// MARK: a folder to choose

/// Chooses a folder of the server (for copy and move): only folders are listed, the way to the one that is open is on top as chips. The button at
/// the bottom takes the folder that is open.
struct FolderPickerSheet: View {
    let card: ServerCard
    /// What is being moved or copied: its name goes into the title.
    let subject: String
    let move: Bool
    let start: String
    let choose: (String) -> Void
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @State private var folder = "/"
    @State private var list: FileList?
    @State private var failure: LinagerError?

    private var title: String { folder == "/" ? "/" : (folder as NSString).lastPathComponent }

    var body: some View {
        let folders = (list?.sorted ?? []).filter { $0.isFolder && !$0.name.hasPrefix(".") }
        VStack(spacing: 0) {
            SheetHead(title: subject, subtitle: L(move ? "srv.pick.moveTo" : "srv.pick.copyTo"), close: { dismiss() })
            Crumbs(folder: folder) { go($0) }.padding(.bottom, 4)
            ScrollView {
                VStack(alignment: .leading, spacing: 0) {
                    if list != nil {
                        if folders.isEmpty {
                            EmptyNote(icon: "folder", title: "srv.pick.empty")
                        } else {
                            ForEach(folders) { e in
                                Button { go(FilePath.child(folder, e.name)) } label: {
                                    HStack(spacing: 12) {
                                        Icon("folder", 20).foregroundStyle(Theme.accentT)
                                        Text(e.name).font(.ub(16)).foregroundStyle(Theme.fg).lineLimit(1)
                                        Spacer()
                                        Icon("right", 16).foregroundStyle(Theme.mute)
                                    }
                                    .padding(.horizontal, 20).frame(minHeight: 48).contentShape(Rectangle())
                                }
                                .buttonStyle(SoftPress())
                            }
                        }
                    } else if let failure {
                        EmptyNote(icon: "alert", title: "srv.files.failed", text: nil).overlay(alignment: .bottom) { Text(failure.text()).font(.ub(13)).foregroundStyle(Theme.mute).padding().offset(y: 60) }
                    } else {
                        ProgressView().tint(Theme.mute).frame(maxWidth: .infinity, minHeight: 80)
                    }
                }
            }
            .scrollIndicators(.hidden)
            PrimaryButton(title: LocalizedStringKey(L(move ? "srv.pick.moveHere" : "srv.pick.copyHere", title))) {
                choose(folder)
                dismiss()
            }
            .padding(.horizontal, 20).padding(.vertical, 10)
        }
        .background(Theme.bg.ignoresSafeArea())
        .presentationCornerRadius(30)
        .onAppear { folder = start }
        .task(id: folder) {
            list = nil
            failure = nil
            do {
                list = try await model.files(serverID: card.id, path: folder)
            } catch let e as LinagerError {
                failure = e
            } catch {
                failure = .unreachable(error.localizedDescription)
            }
        }
    }

    private func go(_ path: String) { withAnimation(Theme.quick) { folder = path } }
}

/// The way to a folder as chips: a tap jumps to any folder on it.
struct Crumbs: View {
    let folder: String
    let go: (String) -> Void

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView(.horizontal) {
                HStack(spacing: 6) {
                    let chain = FilePath.chain(folder)
                    crumb("/", icon: "disk", path: "/", current: chain.isEmpty)
                    ForEach(Array(chain.enumerated()), id: \.offset) { i, p in
                        Icon("right", 12).foregroundStyle(Theme.mute)
                        crumb((p as NSString).lastPathComponent, icon: nil, path: p, current: i == chain.count - 1)
                    }
                    Color.clear.frame(width: 1, height: 1).id("end")
                }
                .padding(.horizontal, 20).padding(.vertical, 4)
            }
            .scrollIndicators(.hidden)
            .onAppear { proxy.scrollTo("end", anchor: .trailing) }
            .onChange(of: folder) { withAnimation { proxy.scrollTo("end", anchor: .trailing) } }
        }
    }

    private func crumb(_ label: String, icon: String?, path: String, current: Bool) -> some View {
        Button { if !current { go(path) } } label: {
            HStack(spacing: 5) {
                if let icon { Icon(icon, 16) }
                Text(label).font(.ub(14, current ? .medium : .regular)).lineLimit(1)
            }
            .foregroundStyle(current ? Theme.fg : Theme.accentT)
            .padding(.horizontal, 12).frame(minHeight: 34)
            .background(Capsule(style: .continuous).fill(current ? Theme.chip : Theme.accentSoft))
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(current ? .isSelected : [])
    }
}
