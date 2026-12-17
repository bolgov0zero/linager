import LinagerKit
import SwiftUI

/// Files of the phone chosen to be sent to the computer that the Assistant shows.
struct DropFiles: Identifiable {
    let id = UUID()
    let urls: [URL]
}

/// The sheet of a file sent from the Assistant: whose folders they are (the person signed in to that session) and three of them. A tap on
/// a folder sends the files there. The computer finds the path itself, writes as that person, and never replaces a file.
struct AssistDropSheet: View {
    let card: ServerCard
    let session: String
    let files: [URL]
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @State private var phase: Phase = .loading
    @State private var dirs: AssistDropDirs?
    @State private var folder: AssistDropFolder = .docs
    @State private var fraction = 0.0
    @State private var current = ""
    @State private var answers: [AssistDropAnswer] = []
    @State private var bytes: Int64 = 0
    @State private var work: Task<Void, Never>?

    private enum Phase: Equatable { case loading, ready, sending, done, failed(String) }

    private var label: String { session == "console" ? L("drop.console") : L("drop.sessionN", session) }
    private var who: String { dirs?.nobody == true ? L("drop.nobody") : (dirs?.user ?? "") }
    private var chip: String { files.count == 1 ? files[0].lastPathComponent : L("drop.count", files.count) }

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            SheetHead(title: L("drop.title"), close: { dismiss() })
            switch phase {
            case .loading:
                ProgressView().frame(maxWidth: .infinity).padding(.vertical, 40)
            case .ready:
                person
                fileRow
                folders
            case .sending:
                person
                sending
            case .done:
                done
            case .failed(let text):
                failed(text)
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 20)
        .padding(.top, 4)
        .background(Theme.bg.ignoresSafeArea())
        .presentationCornerRadius(30)
        .presentationDetents([.medium, .large])
        .task { await load() }
        .onDisappear { work?.cancel() }
    }

    // MARK: the parts

    private var person: some View {
        HStack(spacing: 12) {
            Icon(dirs?.nobody == true ? "lock" : "user", 24).foregroundStyle(Theme.fg2)
            VStack(alignment: .leading, spacing: 0) {
                Text(who).font(.ub(15, .bold, relativeTo: .body)).foregroundStyle(Theme.fg).lineLimit(1)
                Text(dirs?.nobody == true ? L("drop.signin") : label).font(.ub(12.5)).foregroundStyle(Theme.mute)
            }
        }
    }

    private var fileRow: some View {
        HStack(spacing: 10) {
            Icon("file", 18).foregroundStyle(Theme.fg2)
            Text(chip).font(.ub(14.5)).foregroundStyle(Theme.fg).lineLimit(1).truncationMode(.middle)
            Spacer(minLength: 8)
            if bytes > 0 { Text(ByteCountFormatter.string(fromByteCount: bytes, countStyle: .file)).font(.ub(12.5)).foregroundStyle(Theme.mute) }
        }
        .padding(.horizontal, 14).padding(.vertical, 11)
        .background(RoundedRectangle(cornerRadius: Theme.rRow, style: .continuous).fill(Theme.hover))
    }

    private var folders: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("drop.where").font(.ub(11.5, .medium)).tracking(0.9).textCase(.uppercase).foregroundStyle(Theme.mute).padding(.top, 6)
            ForEach(AssistDropFolder.allCases) { f in
                let path = dirs?.path(of: f)
                Button { send(to: f) } label: {
                    HStack(spacing: 12) {
                        Icon(Self.icon(f), 20).foregroundStyle(Theme.fg2)
                        VStack(alignment: .leading, spacing: 1) {
                            Text(Self.title(f)).font(.ub(15.5)).foregroundStyle(Theme.fg)
                            Text(dirs?.nobody == true ? "—" : (path ?? "")).font(.ub(11.5)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.head)
                        }
                        Spacer(minLength: 8)
                        Icon("right", 16).foregroundStyle(Theme.mute)
                    }
                    .padding(.horizontal, 14).padding(.vertical, 12)
                    .background(RoundedRectangle(cornerRadius: Theme.rRow, style: .continuous).fill(Theme.hover))
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .disabled(dirs?.nobody == true || path == nil)
                .opacity(dirs?.nobody == true || path == nil ? 0.45 : 1)
            }
            if dirs?.nobody == true {
                Text("drop.nobodyHint").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.top, 4)
            }
        }
    }

    private var sending: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Icon("upload", 16).foregroundStyle(Theme.fg2)
                Text(L("drop.sending", Self.title(folder))).font(.ub(14.5)).foregroundStyle(Theme.fg)
                Spacer()
                Text("\(Int(fraction * 100))%").font(.ub(12.5)).foregroundStyle(Theme.mute)
            }
            ProgressView(value: fraction).tint(Theme.accent)
            Text(current).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.middle)
            SecondaryButton(title: "common.cancel") { work?.cancel(); phase = .ready }
        }
    }

    private var done: some View {
        let renamed = answers.contains { $0.renamed }
        return VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 12) {
                Icon("check", 26).foregroundStyle(Theme.okT)
                VStack(alignment: .leading, spacing: 0) {
                    Text(L("drop.done", Self.title(folder))).font(.ub(16, .bold, relativeTo: .headline)).foregroundStyle(Theme.fg)
                    Text("\(answers.last?.user ?? who), \(label)").font(.ub(12.5)).foregroundStyle(Theme.mute)
                }
            }
            if answers.count == 1, let a = answers.first {
                Text(a.path).font(.ub(12)).foregroundStyle(Theme.fg2).textSelection(.enabled)
            }
            if renamed { Text("drop.renamed").font(.ub(12.5)).foregroundStyle(Theme.warnT) }
            PrimaryButton(title: "common.close") { dismiss() }
        }
    }

    private func failed(_ text: String) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 12) {
                Icon("alert", 26).foregroundStyle(Theme.warnT)
                VStack(alignment: .leading, spacing: 2) {
                    Text("drop.failed").font(.ub(16, .bold, relativeTo: .headline)).foregroundStyle(Theme.fg)
                    Text(text).font(.ub(13)).foregroundStyle(Theme.mute)
                }
            }
            if !answers.isEmpty { Text("drop.partial").font(.ub(12.5)).foregroundStyle(Theme.mute) }
            PrimaryButton(title: "common.close") { dismiss() }
        }
    }

    // MARK: work

    private static func title(_ f: AssistDropFolder) -> String { L("drop." + f.rawValue) }

    private static func icon(_ f: AssistDropFolder) -> String {
        switch f {
        case .desk: "monitor"
        case .docs: "file"
        case .down: "download"
        }
    }

    private func load() async {
        // the size of what was chosen: the files are read only while the system lets this application look at them
        bytes = files.reduce(0) { sum, url in
            let access = url.startAccessingSecurityScopedResource()
            defer { if access { url.stopAccessingSecurityScopedResource() } }
            return sum + Int64((try? url.resourceValues(forKeys: [.fileSizeKey]).fileSize) ?? 0)
        }
        do {
            dirs = try await model.assistantDropDirs(serverID: card.id, session: session)
            phase = .ready
        } catch let e as LinagerError {
            phase = .failed(Self.text(e))
        } catch {
            phase = .failed(error.localizedDescription)
        }
    }

    private func send(to f: AssistDropFolder) {
        folder = f
        fraction = 0
        answers = []
        phase = .sending
        let batch = AssistDrop.newBatch()
        let urls = files
        let id = card.id
        let place = session
        work = Task {
            do {
                for (i, url) in urls.enumerated() {
                    let access = url.startAccessingSecurityScopedResource()
                    defer { if access { url.stopAccessingSecurityScopedResource() } }
                    current = url.lastPathComponent
                    let a = try await model.assistantDrop(serverID: id, session: place, folder: f, batch: batch, name: url.lastPathComponent, from: url) { p in
                        Task { @MainActor in fraction = (Double(i) + p) / Double(urls.count) }
                    }
                    answers.append(a)
                }
                fraction = 1
                phase = .done
                if !answers.contains(where: { $0.renamed }) {
                    try? await Task.sleep(for: .seconds(2.5))
                    if phase == .done { dismiss() }
                }
            } catch is CancellationError {
                // the sheet was closed or the sending was cancelled: what was sent stays on the computer
            } catch let e as LinagerError {
                phase = .failed(Self.text(e))
            } catch {
                if Task.isCancelled { return }
                phase = .failed(error.localizedDescription)
            }
        }
    }

    /// What is said about a failure: the refusals of this route have words of their own.
    private static func text(_ e: LinagerError) -> String {
        switch e {
        case .server(let status, _) where status == 501: L("drop.err.old")
        case .accessDenied, .noPermission: L("drop.err.forbidden")
        case .tooLarge: L("drop.err.tooLarge")
        case .server(let status, _) where status == 507: L("drop.err.noSpace")
        default: e.text()
        }
    }
}
