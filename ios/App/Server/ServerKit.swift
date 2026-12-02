import LinagerKit
import SwiftUI

// The pieces the pages of management of a server share: Docker, the accounts, the firewall, the network, the security and the settings of Windows.
// They draw what docs/design/ios/manage.html draws; a sheet is the one of the administration (SheetFrame).

// MARK: asking from a sheet

/// The popovers of the application lie under a sheet: the sheet goes down first, then the page asks.
@MainActor
func askAfterSheet(_ pop: PopCenter, _ ask: AdminAsk) {
    Task {
        try? await Task.sleep(for: .milliseconds(380))
        pop.ask(ask.title, message: ask.message, button: ask.button, destructive: ask.destructive, action: ask.run)
    }
}

extension View {
    /// A sheet over a page of a server.
    func pageSheet<Item: Identifiable, Content: View>(_ item: Binding<Item?>, detents: @escaping (Item) -> Set<PresentationDetent> = { _ in [.large] },
                                                     @ViewBuilder content: @escaping (Item) -> Content) -> some View {
        sheet(item: item) { value in
            content(value)
                .presentationDetents(detents(value))
                .presentationDragIndicator(.visible)
                .presentationCornerRadius(32)
        }
    }
}

// MARK: choosing

/// A choice of one of a few short words: a track with the chosen one raised.
struct SegBar<V: Hashable>: View {
    let options: [(V, String)]
    @Binding var selection: V
    var enabled = true

    var body: some View {
        HStack(spacing: 4) {
            ForEach(options.indices, id: \.self) { i in
                let on = options[i].0 == selection
                Button {
                    if !on { Haptics.choose() }
                    withAnimation(Theme.quick) { selection = options[i].0 }
                } label: {
                    Text(options[i].1).font(.ub(13.5, on ? .medium : .regular)).foregroundStyle(on ? Theme.accentT : Theme.chipFg)
                        .lineLimit(1).minimumScaleFactor(0.75)
                        .frame(maxWidth: .infinity).frame(height: 34)
                        .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(on ? Theme.accentSoft : .clear))
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityAddTraits(on ? .isSelected : [])
            }
        }
        .padding(4)
        .background(RoundedRectangle(cornerRadius: Theme.rSeg, style: .continuous).fill(Theme.chip))
        .disabled(!enabled)
    }
}

/// A line with a switch. The switch does not move by itself: `action` asks, and the new state comes from the server.
struct SwitchLine: View {
    let title: String
    let isOn: Bool
    var enabled = true
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack {
                Text(title).font(.ub(15.5)).foregroundStyle(Theme.fg).multilineTextAlignment(.leading)
                Spacer(minLength: 12)
                PillSwitch(isOn: isOn)
            }
            .padding(.horizontal, 20).padding(.vertical, 9)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(!enabled)
        .opacity(enabled ? 1 : 0.45)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(Text(title))
        .accessibilityValue(Text(isOn ? "common.on" : "common.off"))
        .accessibilityAddTraits(.isButton)
    }
}

// MARK: blocks of a page

/// The caption of a block with a link at the right.
struct BlockTitle: View {
    let title: String
    var link: String?
    var action: () -> Void = {}

    var body: some View {
        HStack(alignment: .firstTextBaseline) {
            Caption(verbatim: title)
            Spacer(minLength: 8)
            if let link {
                Button(action: action) {
                    Text(link).font(.ub(13.5, .medium)).foregroundStyle(Theme.accentT).lineLimit(1).padding(.vertical, 4).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
            }
        }
        .padding(.horizontal, 20).padding(.top, 20).padding(.bottom, 6)
    }
}

/// The card at the top of a page: an icon, a title, a small line and what the card holds.
struct InfoCard<Content: View>: View {
    let icon: String
    let title: String
    var sub: String?
    var mono = false
    var trailing: AnyView?
    @ViewBuilder var content: () -> Content

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 12) {
                Icon(icon, 22).foregroundStyle(Theme.accentT)
                    .frame(width: 42, height: 42)
                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.accentSoft))
                VStack(alignment: .leading, spacing: 1) {
                    Text(title).font(mono ? .ubMono(16.5, .bold) : .ub(16.5, .bold)).foregroundStyle(Theme.fg).lineLimit(2).minimumScaleFactor(0.8)
                    if let sub, !sub.isEmpty { Text(sub).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(2) }
                }
                Spacer(minLength: 8)
                if let trailing { trailing }
            }
            content()
        }
        .padding(16)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(RoundedRectangle(cornerRadius: 24, style: .continuous).fill(Theme.fg.opacity(0.04)))
        .overlay(RoundedRectangle(cornerRadius: 24, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .padding(.horizontal, 16).padding(.top, 10)
    }
}

extension InfoCard where Content == EmptyView {
    init(icon: String, title: String, sub: String? = nil, mono: Bool = false, trailing: AnyView? = nil) {
        self.init(icon: icon, title: title, sub: sub, mono: mono, trailing: trailing, content: { EmptyView() })
    }
}

/// A line inside a card: a small icon and a few words.
struct CardLine: View {
    let icon: String
    let text: String
    var mono = false

    var body: some View {
        HStack(spacing: 8) {
            Icon(icon, 16).foregroundStyle(Theme.mute)
            Text(text).font(mono ? .ubMono(13) : .ub(13.5)).foregroundStyle(Theme.fg2).lineLimit(1).truncationMode(.middle).textSelection(.enabled)
            Spacer(minLength: 0)
        }
    }
}

/// A line that leads to a sheet: an icon, a name, what is there, a badge.
struct NavRow: View {
    let icon: String
    let title: String
    var sub: String?
    var badge: String?
    var tone: TextBadge.Tone = .mute
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 12) {
                RecordSign(icon: icon)
                VStack(alignment: .leading, spacing: 1) {
                    Text(title).font(.ub(15.5, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                    if let sub, !sub.isEmpty { Text(sub).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1) }
                }
                Spacer(minLength: 8)
                if let badge { TextBadge(text: badge, tone: tone) }
                Icon("right", 14).foregroundStyle(Theme.mute)
            }
            .padding(.horizontal, 20).padding(.vertical, 8)
            .frame(minHeight: 52)
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress())
    }
}

/// The sign at the start of a record: an icon on a calm tile.
struct RecordSign: View {
    let icon: String

    var body: some View {
        Icon(icon, 18).foregroundStyle(Theme.fg2)
            .frame(width: 34, height: 34)
            .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(Theme.chip))
    }
}

/// A few words about what the page or the sheet is about, with an icon on a tint.
struct NoteBlock: View {
    enum Tone { case info, warn, ok }
    var tone: Tone = .info
    var icon = "info"
    let text: String

    var body: some View {
        let (fg, bg): (Color, Color) = switch tone {
        case .info: (Theme.accentT, Theme.accentSoft)
        case .warn: (Theme.warnT, Theme.warnS)
        case .ok: (Theme.okT, Theme.okS)
        }
        HStack(alignment: .top, spacing: 10) {
            Icon(icon, 18)
            Text(text).font(.ub(13.5)).fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 0)
        }
        .foregroundStyle(fg)
        .padding(12)
        .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(bg))
        .padding(.horizontal, 20).padding(.vertical, 6)
    }
}

/// A fact of a sheet: the name at the left, the value (a word or a badge) at the right.
struct SheetFact: View {
    let title: String
    let value: String
    var mono = false
    var badge: TextBadge.Tone?

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 16) {
            Text(title).font(.ub(14.5)).foregroundStyle(Theme.mute).lineLimit(1)
            Spacer(minLength: 8)
            if let badge {
                TextBadge(text: value, tone: badge)
            } else {
                Text(value).font(mono ? .ubMono(14) : .ub(14.5)).foregroundStyle(Theme.fg)
                    .multilineTextAlignment(.trailing).lineLimit(3).textSelection(.enabled)
            }
        }
        .padding(.horizontal, 20).padding(.vertical, 9)
        .accessibilityElement(children: .combine)
    }
}

// MARK: a draft and its application

/// A bar stands at the bottom of the page: the dock of the minimized connections makes way for it.
struct BottomBarKey: PreferenceKey {
    static let defaultValue = false
    static func reduce(value: inout Bool, nextValue: () -> Bool) { value = value || nextValue() }
}

/// What is changed and not applied yet: the bar at the bottom of the page.
struct DraftBar: View {
    let text: String
    var busy = false
    let revert: () -> Void
    let apply: () -> Void
    @Environment(\.shellInsets) private var insets

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text(text).font(.ub(14, .medium)).foregroundStyle(Theme.fg).lineLimit(2)
            HStack(spacing: 8) {
                ShortButton(title: L("srv.draft.revert"), enabled: !busy, action: revert)
                ShortButton(title: L("srv.draft.apply"), primary: true, busy: busy, action: apply)
            }
        }
        .padding(14)
        .background(RoundedRectangle(cornerRadius: 24, style: .continuous).fill(Theme.pop))
        .overlay(RoundedRectangle(cornerRadius: 24, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .shadow(color: Theme.shadow, radius: 18, x: 0, y: 10)
        .padding(.horizontal, 12).padding(.bottom, insets.bottom + 12)
        .transition(.move(edge: .bottom).combined(with: .opacity))
        .preference(key: BottomBarKey.self, value: true)
    }
}

/// The wait after a change of the network or of the firewall: the agent rolls it back by itself unless it is confirmed in time.
struct CountdownSheet: View {
    let change: PendingChange
    let what: String
    /// Both return the text of an error, or nil when the server took the answer.
    let confirm: () async -> String?
    let rollback: () async -> String?
    /// The time ran out: the agent has rolled the change back.
    let expired: () -> Void

    @State private var working = false
    @State private var error: String?
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        SheetFrame(title: L("srv.apply.title"), closable: false) {
            VStack(alignment: .leading, spacing: 8) {
                TimelineView(.periodic(from: .now, by: 1)) { context in
                    let left = max(0, Int((change.deadline - context.date.timeIntervalSince1970).rounded(.up)))
                    HStack(alignment: .firstTextBaseline, spacing: 8) {
                        Text("\(left)").font(.ub(56, .bold)).monospacedDigit().foregroundStyle(left <= 10 ? Theme.critT : Theme.fg)
                        Text("srv.apply.seconds").font(.ub(14)).foregroundStyle(Theme.mute)
                    }
                    .frame(maxWidth: .infinity)
                    .onChange(of: left) { _, now in if now == 0 && !working { expired(); dismiss() } }
                }
                Text(L("srv.apply.text", what)).font(.ub(14)).foregroundStyle(Theme.mute).fixedSize(horizontal: false, vertical: true).padding(.horizontal, 20)
                InlineError(text: error)
            }
        } footer: {
            ShortButton(title: L("srv.apply.rollback"), danger: true, enabled: !working) { run(rollback) }
            ShortButton(title: L("srv.apply.confirm"), primary: true, busy: working) { run(confirm) }
        }
        .interactiveDismissDisabled()
    }

    private func run(_ action: @escaping () async -> String?) {
        working = true
        Task {
            error = await action()
            working = false
            if error == nil { dismiss() }
        }
    }
}

// MARK: a stream of a job in a sheet

/// A job of the agent that tells what it does (a pull, an update, a log), in a sheet.
struct StreamJob: Identifiable {
    let id = UUID()
    let title: String
    let stream: ServerStream
    /// A log never ends by itself; a job does, and the page reads its data again then.
    var isLog = false
}

struct StreamSheet: View {
    let serverID: String
    let job: StreamJob
    var finished: () -> Void = {}

    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @State private var log = LogModel()
    @State private var follow = true

    var body: some View {
        SheetFrameFill(title: job.title, subtitle: status) {
            LogBox(log: log, follow: $follow)
                .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.term))
                .clipShape(RoundedRectangle(cornerRadius: 18, style: .continuous))
                .overlay { if log.phase == .connecting { ProgressView().tint(Theme.mute) } }
                .padding(.horizontal, 16)
        } footer: {
            ShortButton(title: L("common.close")) { dismiss() }
        }
        .task { await run() }
    }

    private var status: String {
        switch log.phase {
        case .connecting: L("srv.log.connecting")
        case .open: job.isLog ? "" : L("srv.job.running")
        case .closed(let reason): reason.isEmpty ? L("srv.job.ended") : reason
        case .failed(let e): e.text()
        }
    }

    private func run() async {
        do {
            let connection = try await model.openStream(serverID: serverID, stream: job.stream)
            await withTaskCancellationHandler {
                log.opened()
                var decoder = Utf8Stream()
                for await event in connection.events {
                    switch event {
                    case .output(let data): log.feed(decoder.append(data))
                    case .closed(let reason, _): log.finished(reason)
                    }
                }
                if log.phase == .open { log.finished() }
            } onCancel: {
                connection.close()
            }
        } catch let e as LinagerError {
            log.failed(e)
        } catch {
            log.failed(.unreachable(error.localizedDescription))
        }
        if !job.isLog { finished() }
    }
}

/// A sheet whose body takes all the height that is left (a log, a long text): SheetFrame scrolls, this one does not.
struct SheetFrameFill<Body: View, Footer: View>: View {
    let title: String
    var subtitle: String?
    @ViewBuilder let content: Body
    @ViewBuilder let footer: Footer
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        VStack(spacing: 0) {
            HStack(spacing: 12) {
                Text(title).font(.ub(21, .bold, relativeTo: .title2)).foregroundStyle(Theme.fg).lineLimit(2)
                Spacer(minLength: 8)
                IconButton(icon: "x", label: "common.close") { dismiss() }
            }
            .padding(.horizontal, 20).padding(.top, 20).padding(.bottom, 4)
            if let subtitle, !subtitle.isEmpty {
                Text(subtitle).font(.ub(13.5)).foregroundStyle(Theme.mute).lineLimit(2).frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 20)
            }
            content.padding(.top, 8).frame(maxHeight: .infinity)
            HStack(spacing: 10) { footer }
                .padding(.horizontal, 16).padding(.top, 10).padding(.bottom, 18)
        }
        .background(Theme.pop.ignoresSafeArea())
    }
}

// MARK: loading

/// Turns an error of a call into the one of the page.
func pageFailure(_ error: Error) -> LinagerError { (error as? LinagerError) ?? .unreachable(error.localizedDescription) }
