import LinagerKit
import SwiftUI

// The state of the streams of text of a server: the journal and the jobs of the updates. (The pages that draw them are in StreamSections.swift.)

/// The lines of a stream as a view shows them. The text comes in many small pieces, so it is gathered and put on the screen a few times a second.
@MainActor @Observable
final class LogModel {
    enum Phase: Equatable { case connecting, open, closed(String), failed(LinagerError) }

    private(set) var lines: [String] = [""]
    /// How many lines went out at the top: the number of a line stays what it was, so the view moves nothing.
    private(set) var firstID = 0
    private(set) var phase: Phase = .connecting
    private var pending = ""
    private var scheduled = false
    private let limit: Int

    init(limit: Int = 2000) { self.limit = limit }

    func reset() {
        lines = [""]
        firstID = 0
        pending = ""
        phase = .connecting
    }

    func opened() { phase = .open }

    func finished(_ reason: String = "") { flush(); phase = .closed(reason) }

    func failed(_ e: LinagerError) { flush(); phase = .failed(e) }

    func feed(_ text: String) {
        guard !text.isEmpty else { return }
        pending += text
        guard !scheduled else { return }
        scheduled = true
        Task { [weak self] in
            try? await Task.sleep(for: .milliseconds(150))
            self?.flush()
        }
    }

    private func flush() {
        scheduled = false
        guard !pending.isEmpty else { return }
        LogText.append(pending, to: &lines, limit: Int.max)
        pending = ""
        if lines.count > limit {
            let cut = lines.count - limit
            lines.removeFirst(cut)
            firstID += cut
        }
    }

    /// The lines with their numbers.
    var rows: [Row] { lines.enumerated().map { Row(id: firstID + $0.offset, text: $0.element) } }

    struct Row: Identifiable { let id: Int; let text: String }
}

/// A job of the updates as the page shows it: no console, each package tells its own state (waiting, working, done, failed) as the agent reports it.
@MainActor @Observable
final class UpdateRun {
    enum Phase: Equatable { case running, finished, failed(String) }

    let title: String
    /// The text of a Windows computer is read by its own parser.
    let windows: Bool
    private(set) var run = AptRun()
    private(set) var phase: Phase = .running

    init(title: String, windows: Bool = false) {
        self.title = title
        self.windows = windows
    }

    /// Reads the stream until it ends, then settles the job: a package that is still open is closed by the agent itself.
    func consume(_ connection: TerminalConnection) async {
        var bytes = Utf8Stream()
        var parser = AptStreamParser()
        var winParser = WinUpdateStreamParser()
        var closedReason = ""
        for await event in connection.events {
            switch event {
            case .output(let data):
                let piece = bytes.append(data)
                if windows {
                    for e in winParser.feed(piece) { run.apply(e) }
                    if let why = WinUpdateStreamParser.failure(in: piece) { run.fail(why) }
                } else {
                    let (text, events) = parser.feed(piece)
                    for e in events { run.apply(e) }
                    run.note(text: text)
                }
            case .closed(let reason, _):
                closedReason = reason
            }
        }
        if Task.isCancelled { return }
        finish(closedReason)
    }

    func fail(_ error: LinagerError) { phase = .failed(error.text()) }

    private func finish(_ reason: String) {
        if run.hasFailure {
            let named = run.order.first { run.state($0) == .error }.map { run.messages[$0] ?? $0 }
            phase = .failed(run.lastError ?? named ?? L("srv.upd.failed"))
        } else {
            phase = .finished
        }
    }

    var running: Bool { phase == .running }
}
