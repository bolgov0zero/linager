import LinagerKit
import SwiftUI

/// Files of the phone chosen to be sent to the folder of a terminal.
struct TermDropRequest: Identifiable {
    let id = UUID()
    let urls: [URL]
    /// The mark of the terminal they go to.
    let mark: String
}

/// The sheet of a file sent from a terminal: the folder the shell is in now, and one button that sends the files there. The computer finds
/// the folder itself, writes as the account the shell runs as, and never replaces a file.
struct TermDropSheet: View {
    let card: ServerCard
    let request: TermDropRequest
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @State private var phase: Phase = .loading
    @State private var dir: TermDropDir?
    @State private var fraction = 0.0
    @State private var current = ""
    @State private var answers: [AssistDropAnswer] = []
    @State private var bytes: Int64 = 0
    @State private var work: Task<Void, Never>?

    private enum Phase: Equatable { case loading, ready, sending, done, failed(String) }

    private var files: [URL] { request.urls }
    private var chip: String { files.count == 1 ? files[0].lastPathComponent : L("drop.count", files.count) }

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            SheetHead(title: L("term.drop.title"), close: { dismiss() })
            switch phase {
            case .loading:
                ProgressView().frame(maxWidth: .infinity).padding(.vertical, 40)
            case .ready:
                place
                fileRow
                if dir?.usable == true {
                    PrimaryButton(title: "term.drop.here") { send() }
                } else {
                    Text(dir?.reason == "closed" ? "term.drop.err.closed" : "term.drop.err.nofolder").font(.ub(13)).foregroundStyle(Theme.warnT)
                }
            case .sending:
                place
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

    private var place: some View {
        HStack(spacing: 12) {
            Icon("folder", 24).foregroundStyle(Theme.fg2)
            VStack(alignment: .leading, spacing: 1) {
                Text(dir?.path ?? "—").font(.ub(14.5, .bold, relativeTo: .body)).foregroundStyle(Theme.fg).lineLimit(2).truncationMode(.head)
                Text(card.name + ((dir?.user ?? "").isEmpty ? "" : " · " + (dir?.user ?? ""))).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1)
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

    private var sending: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Icon("upload", 16).foregroundStyle(Theme.fg2)
                Text("term.drop.sending").font(.ub(14.5)).foregroundStyle(Theme.fg)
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
                    Text("term.drop.done").font(.ub(16, .bold, relativeTo: .headline)).foregroundStyle(Theme.fg)
                    Text(dir?.path ?? "").font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.head)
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
            if !answers.isEmpty { Text("term.drop.partial").font(.ub(12.5)).foregroundStyle(Theme.mute) }
            PrimaryButton(title: "common.close") { dismiss() }
        }
    }

    // MARK: work

    private func load() async {
        // the size of what was chosen: the files are read only while the system lets this application look at them
        bytes = files.reduce(0) { sum, url in
            let access = url.startAccessingSecurityScopedResource()
            defer { if access { url.stopAccessingSecurityScopedResource() } }
            return sum + Int64((try? url.resourceValues(forKeys: [.fileSizeKey]).fileSize) ?? 0)
        }
        do {
            dir = try await model.terminalDropDir(serverID: card.id, mark: request.mark)
            phase = .ready
        } catch let e as LinagerError {
            phase = .failed(Self.text(e))
        } catch {
            phase = .failed(error.localizedDescription)
        }
    }

    private func send() {
        fraction = 0
        answers = []
        phase = .sending
        let batch = AssistDrop.newBatch()
        let urls = files
        let id = card.id
        let mark = request.mark
        work = Task {
            do {
                for (i, url) in urls.enumerated() {
                    let access = url.startAccessingSecurityScopedResource()
                    defer { if access { url.stopAccessingSecurityScopedResource() } }
                    current = url.lastPathComponent
                    let a = try await model.terminalDrop(serverID: id, mark: mark, batch: batch, name: url.lastPathComponent, from: url) { p in
                        Task { @MainActor in fraction = (Double(i) + p) / Double(urls.count) }
                    }
                    answers.append(a)
                }
                fraction = 1
                phase = .done
                if !answers.contains(where: { $0.renamed }) {
                    try? await Task.sleep(for: .seconds(1))
                    if phase == .done { dismiss() }
                }
            } catch is CancellationError {
                // the sheet was closed or the sending was cancelled: what was sent stays in the folder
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
        case .server(let status, _) where status == 404: L("term.drop.err.closed")
        case .accessDenied, .noPermission: L("drop.err.forbidden")
        case .tooLarge: L("drop.err.tooLarge")
        case .server(let status, _) where status == 507: L("drop.err.noSpace")
        default: e.text()
        }
    }
}
