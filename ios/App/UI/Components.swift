import LinagerKit
import SwiftUI

// The small parts every screen is made of: the icon, the dot of a state, the badges, the meter, the caption of a block.
// They draw what docs/design/ios/index.html draws (the badges are the ones of the desktop client).

/// An icon of the set of the application (Icons.xcassets, made from the mockup by ios/tools/gen_icons.py).
struct Icon: View {
    let name: String
    var size: CGFloat = 22

    init(_ name: String, _ size: CGFloat = 22) {
        self.name = name
        self.size = size
    }

    var body: some View {
        Image("ic-" + name)
            .renderingMode(.template)
            .resizable()
            .scaledToFit()
            .frame(width: size, height: size)
            .accessibilityHidden(true)
    }
}

/// The icon that a web resource was given when it was made: a Lucide name of the pack of the resources (`wi-<name>` in the assets, made from
/// docs/design/icons/icons.json). A name that the application does not have is a globe.
struct WebIcon: View {
    let name: String
    var size: CGFloat = 18

    var body: some View {
        let asset = UIImage(named: "wi-" + name) != nil ? "wi-" + name : "wi-globe"
        Image(asset)
            .renderingMode(.template)
            .resizable()
            .scaledToFit()
            .frame(width: size, height: size)
            .accessibilityHidden(true)
    }
}

extension Level {
    /// The colour of the dot of a state.
    var tint: Color {
        switch self {
        case .ok: Theme.ok
        case .warn: Theme.warn
        case .crit: Theme.crit
        case .off: Theme.off
        }
    }
}

extension MeterLevel {
    var tint: Color {
        switch self {
        case .ok: Theme.bar
        case .warn: Theme.warn
        case .crit: Theme.crit
        }
    }
}

/// The dot of the state of a server, with its halo (the offline one has none).
struct LevelDot: View {
    let level: Level
    var size: CGFloat = 8

    var body: some View {
        Circle()
            .fill(level.tint)
            .frame(width: size, height: size)
            .background(Circle().fill(level.tint.opacity(level == .off ? 0 : 0.2)).frame(width: size + 6, height: size + 6))
            .frame(width: size + 6, height: size + 6)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(level.title)
    }
}

/// "L" or "W": the system of a server, green for Linux and blue for Windows.
struct OSMark: View {
    let card: ServerCard

    var body: some View {
        let win = isWindows(card.os)
        let c = win ? Theme.accentT : Theme.okT
        let base = win ? Theme.accent : Theme.ok
        Text(win ? "W" : "L")
            .font(.ubMono(11, .bold, relativeTo: .caption2))
            .tracking(0.4)
            .foregroundStyle(c)
            .padding(.horizontal, 5)
            .frame(minWidth: 18, minHeight: 18)
            .background(RoundedRectangle(cornerRadius: 4, style: .continuous).fill(base.opacity(win ? 0.12 : 0.10)))
            .overlay(RoundedRectangle(cornerRadius: 4, style: .continuous).strokeBorder(base.opacity(win ? 0.45 : 0.40), lineWidth: 1))
            .fixedSize()
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(win ? "Windows" : "Linux")
    }
}

extension ChipTone {
    var fg: Color {
        switch self {
        case .mute: Theme.chipFg
        case .info: Theme.accentT
        case .warn: Theme.warnT
        case .crit: Theme.critT
        }
    }

    var bg: Color {
        switch self {
        case .mute: Theme.fg.opacity(0.07)
        case .info: Theme.accentSoft
        case .warn: Theme.warnS
        case .crit: Theme.critS
        }
    }
}

extension ChipID {
    /// The icon of a badge of a state; the offline one has a word instead.
    var icon: String? {
        switch self {
        case .offline: nil
        case .failed, .agentOld: "alert"
        case .reboot: "power"
        case .updates: "arrowup"
        case .images: "container"
        case .agentUpdate: "sparkles"
        }
    }
}

extension Chip {
    /// What the badge says in words (VoiceOver, the list on the page of a server).
    var words: String {
        switch id {
        case .offline: L("b.offline")
        case .failed: L("b.failed", n ?? 0)
        case .reboot: L("b.reboot")
        case .updates: L("b.updates", n ?? 0)
        case .images: L("b.images", n ?? 0)
        case .agentUpdate: L("b.agentUpdate")
        case .agentOld: L("b.agentOld")
        }
    }
}

/// The compact badge of a state: an icon and a number (only "no connection" has a word); the colour says how much.
struct StateChip: View {
    let chip: Chip

    var body: some View {
        HStack(spacing: 3) {
            if let icon = chip.id.icon { Icon(icon, 11) }
            if chip.id == .offline {
                Text("b.offline").font(.ub(11.5, .medium, relativeTo: .caption2))
            } else if let n = chip.n {
                Text("\(n)").font(.ubMono(12, .medium, relativeTo: .caption2))
            }
        }
        .padding(.horizontal, chip.id == .offline ? 6 : 4)
        .frame(height: 18)
        .foregroundStyle(chip.tone.fg)
        .background(RoundedRectangle(cornerRadius: 5, style: .continuous).fill(chip.tone.bg))
        .fixedSize()
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(chip.words)
    }
}

/// Up to `max` badges and "+N" for the rest.
struct StateChips: View {
    let chips: [Chip]
    var max = 3

    var body: some View {
        let v = visibleChips(chips, max: max)
        HStack(spacing: 4) {
            ForEach(v.shown) { StateChip(chip: $0) }
            if !v.rest.isEmpty {
                Text("+\(v.rest.count)")
                    .font(.ubMono(12, .medium, relativeTo: .caption2))
                    .padding(.horizontal, 4)
                    .frame(height: 18)
                    .foregroundStyle((v.rest.map(\.tone).max() ?? .mute).fg)
                    .background(RoundedRectangle(cornerRadius: 5, style: .continuous).fill((v.rest.map(\.tone).max() ?? .mute).bg))
                    .accessibilityLabel(L("b.more", v.rest.count))
            }
        }
    }
}

/// A badge with a word: the status of a service, the time of an answer.
struct TextBadge: View {
    enum Tone { case mute, ok, warn, bad, info }
    let text: String
    var tone: Tone = .mute

    var body: some View {
        let (fg, bg): (Color, Color) = {
            switch tone {
            case .mute: (Theme.chipFg, Theme.chip)
            case .ok: (Theme.okT, Theme.okS)
            case .warn: (Theme.warnT, Theme.warnS)
            case .bad: (Theme.critT, Theme.critS)
            case .info: (Theme.accentT, Theme.accentSoft)
            }
        }()
        Text(text)
            .font(.ub(11.5, .medium, relativeTo: .caption))
            .lineLimit(1)
            .padding(.horizontal, 7)
            .frame(height: 20)
            .foregroundStyle(fg)
            .background(RoundedRectangle(cornerRadius: 5, style: .continuous).fill(bg))
            .overlay {
                if tone == .mute { RoundedRectangle(cornerRadius: 5, style: .continuous).strokeBorder(Theme.line, lineWidth: 1) }
            }
            .fixedSize()
    }
}

/// A tag of a server as a small letter on the colour of the tag.
struct TagMark: View {
    let tag: TagItem

    var body: some View {
        let c = Color(rgb: TagPalette.rgb(tag.color))
        Text(tagLetter(tag.name))
            .font(.ub(11, .bold, relativeTo: .caption2))
            .foregroundStyle(c)
            .frame(width: 18, height: 18)
            .background(RoundedRectangle(cornerRadius: 4, style: .continuous).fill(c.opacity(0.18)))
            .overlay(RoundedRectangle(cornerRadius: 4, style: .continuous).strokeBorder(c.opacity(0.38), lineWidth: 1))
            .accessibilityLabel(L("b.tag", tag.name))
    }
}

/// The mark of Quick Support. It stands inside its button, over it, so neither the button nor its neighbours change.
struct QSMark: View {
    var body: some View {
        Text(verbatim: "QS")
            .font(.custom("Ubuntu-Bold", fixedSize: 8.5))
            .foregroundStyle(Theme.onAccent)
            .padding(.horizontal, 3)
            .frame(height: 12)
            .background(Capsule(style: .continuous).fill(Theme.warn))
            .allowsHitTesting(false)
            .accessibilityLabel(Text(verbatim: "Quick Support"))
    }
}

/// A frame inside a button that breathes while a computer of Quick Support waits to be noticed; steady when motion is reduced.
/// The breathing is one repeating animation of the opacity. It must not be a PhaseAnimator or anything else that builds the view
/// again and again: with that, no button on the screen took a tap while the frame breathed.
struct QSPulse: ViewModifier {
    let on: Bool
    let radius: CGFloat

    func body(content: Content) -> some View {
        content.overlay {
            if on { QSBreath(radius: radius).allowsHitTesting(false) }
        }
    }
}

private struct QSBreath: View {
    let radius: CGFloat
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var bright = false

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: radius, style: .continuous)
        shape.fill(Theme.warn.opacity(0.16))
            .overlay(shape.strokeBorder(Theme.warn, lineWidth: 1))
            .opacity(still || bright ? 1 : 0.1)
            .animation(still ? nil : .easeInOut(duration: 1).repeatForever(autoreverses: true), value: bright)
            .onAppear { bright = true }
    }
}

/// The shield of a computer where Quick Support has the rights of an administrator: the size of a tag mark, the colour of a warning.
struct ElevatedMark: View {
    var body: some View {
        Icon("shield", 11)
            .foregroundStyle(Theme.warnT)
            .frame(width: 18, height: 18)
            .background(RoundedRectangle(cornerRadius: 4, style: .continuous).fill(Theme.warnS))
            .accessibilityLabel(L("qs.elevated"))
    }
}

/// The marks that stand after the name of a server: the system, and the tags (as many as fit the habit of the desktop application: three, then a count).
struct CardMarks: View {
    let card: ServerCard
    private let most = 3

    var body: some View {
        HStack(spacing: 4) {
            OSMark(card: card)
            ForEach(card.tags.prefix(most)) { TagMark(tag: $0) }
            if card.tags.count > most {
                Text("+\(card.tags.count - most)").font(.ub(11, .medium, relativeTo: .caption2)).foregroundStyle(Theme.mute)
            }
        }
        .fixedSize()
    }
}

/// A thin bar with the value of a meter: grey while it is in order, amber from 75 and red from 90.
struct MeterBar: View {
    let value: Double
    var height: CGFloat = 3
    var track = Theme.track

    var body: some View {
        GeometryReader { g in
            ZStack(alignment: .leading) {
                Capsule().fill(track)
                Capsule().fill(meter(value).tint).frame(width: max(0, min(1, value / 100)) * g.size.width)
            }
        }
        .frame(height: height)
        .animation(.easeOut(duration: 0.35), value: value)
        .accessibilityHidden(true)
    }
}

/// The small caption over a block: "LOAD", "DETAILS".
struct Caption: View {
    let text: Text
    init(_ key: LocalizedStringKey) { text = Text(key) }
    init(verbatim: String) { text = Text(verbatim: verbatim) }

    var body: some View {
        text
            .font(.ub(11, .regular, relativeTo: .caption2))
            .tracking(1)
            .textCase(.uppercase)
            .foregroundStyle(Theme.mute)
            .accessibilityAddTraits(.isHeader)
    }
}

/// A line of a list of facts: the name at the left, the value at the right.
struct FactRow: View {
    let title: LocalizedStringKey
    let value: String
    var mono = false
    var tint: Color?

    init(_ title: LocalizedStringKey, _ value: String, mono: Bool = false, tint: Color? = nil) {
        self.title = title
        self.value = value
        self.mono = mono
        self.tint = tint
    }

    var body: some View {
        HStack(spacing: 16) {
            Text(title).font(.ub(14.5)).foregroundStyle(Theme.mute).lineLimit(1).fixedSize()
            Spacer(minLength: 8)
            Text(value)
                .font(mono ? .ubMono(14.5) : .ub(14.5))
                .foregroundStyle(tint ?? Theme.fg)
                .lineLimit(1).minimumScaleFactor(0.7).truncationMode(.middle)
                .textSelection(.enabled)
        }
        .padding(.horizontal, 20)
        .padding(.vertical, 12)
        .accessibilityElement(children: .combine)
    }
}

extension Color {
    init(rgb: UInt32) {
        self.init(red: Double((rgb >> 16) & 0xFF) / 255, green: Double((rgb >> 8) & 0xFF) / 255, blue: Double(rgb & 0xFF) / 255)
    }
}

/// A button that only shows a soft press (no system highlight).
struct SoftPress: ButtonStyle {
    var radius: CGFloat = Theme.rRow

    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .background(RoundedRectangle(cornerRadius: radius, style: .continuous).fill(configuration.isPressed ? Theme.hover : .clear))
            .animation(.easeOut(duration: 0.12), value: configuration.isPressed)
    }
}

/// A round hit area for an icon of a bar.
struct IconButton: View {
    let icon: String
    let label: LocalizedStringKey
    var tint: Color = Theme.fg2
    var on = false
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            Icon(icon, 22)
                .foregroundStyle(on ? Theme.accentT : tint)
                .frame(width: 44, height: 44)
                .background(Circle().fill(on ? Theme.accentSoft : .clear))
                .contentShape(Circle())
        }
        .buttonStyle(SoftPress(radius: 22))
        .accessibilityLabel(Text(label))
    }
}

/// The one transient message of the application: a pill near the bottom that goes by itself.
@MainActor
@Observable
final class Toaster {
    private(set) var text: String?
    private var task: Task<Void, Never>?

    func show(_ message: String) {
        task?.cancel()
        withAnimation(Theme.snap) { text = message }
        task = Task {
            try? await Task.sleep(for: .seconds(2.2))
            if !Task.isCancelled { withAnimation(Theme.snap) { text = nil } }
        }
    }
}

struct ToastLayer: View {
    @Environment(Toaster.self) private var toaster

    var body: some View {
        VStack {
            Spacer()
            if let t = toaster.text {
                Text(t)
                    .font(.ub(13.5, .regular, relativeTo: .footnote))
                    .foregroundStyle(Theme.bg)
                    .multilineTextAlignment(.center)
                    .padding(.horizontal, 16).padding(.vertical, 10)
                    .background(Capsule(style: .continuous).fill(Theme.fg))
                    .padding(.bottom, 96)
                    .padding(.horizontal, 24)
                    .transition(.move(edge: .bottom).combined(with: .opacity))
            }
        }
        .allowsHitTesting(false)
    }
}

// MARK: forms

/// A field of a form: a calm rounded box with the text inside (a secret one when `secure`).
struct InputField: View {
    let title: LocalizedStringKey
    @Binding var text: String
    var secure = false
    var mono = false
    var keyboard: UIKeyboardType = .default
    var content: UITextContentType?
    var submit: (() -> Void)?
    var submitLabel: SubmitLabel = .done

    var body: some View {
        Group {
            if secure {
                SecureField("", text: $text, prompt: Text(title).foregroundStyle(Theme.mute))
            } else {
                TextField("", text: $text, prompt: Text(title).foregroundStyle(Theme.mute))
            }
        }
        .font(mono ? .ubMono(17) : .ub(17))
        .foregroundStyle(Theme.fg)
        .tint(Theme.accent)
        .keyboardType(keyboard)
        .textContentType(content)
        .textInputAutocapitalization(.never)
        .autocorrectionDisabled()
        .submitLabel(submitLabel)
        .onSubmit { submit?() }
        .padding(.horizontal, 16)
        .frame(height: 52)
        .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.chip))
    }
}

/// The main button of a screen: the accent on a capsule. It shows a wait while `busy`.
struct PrimaryButton: View {
    let title: LocalizedStringKey
    var busy = false
    var enabled = true
    var destructive = false
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 10) {
                if busy { ProgressView().tint(Theme.onAccent) }
                Text(title).font(.ub(17, .medium))
            }
            .foregroundStyle(enabled ? Theme.onAccent : Theme.mute)
            .frame(maxWidth: .infinity).frame(height: 52)
            .background(Capsule(style: .continuous).fill(enabled ? (destructive ? Theme.crit : Theme.accent) : Theme.chip))
        }
        .buttonStyle(.plain)
        .disabled(!enabled || busy)
        .animation(.easeOut(duration: 0.15), value: enabled)
    }
}

/// The quiet button: the same capsule in the colour of the chips.
struct SecondaryButton: View {
    let title: LocalizedStringKey
    var icon: String?
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 10) {
                if let icon { Icon(icon, 20) }
                Text(title).font(.ub(16, .medium))
            }
            .foregroundStyle(Theme.fg)
            .frame(maxWidth: .infinity).frame(height: 50)
            .background(Capsule(style: .continuous).fill(Theme.chip))
        }
        .buttonStyle(.plain)
    }
}

/// A line of an error or a warning under a field.
struct FormNote: View {
    let text: String
    var tone: TextBadge.Tone = .bad

    var body: some View {
        HStack(alignment: .top, spacing: 8) {
            Icon("alert", 16).padding(.top, 2)
            Text(text).font(.ub(13.5)).fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 0)
        }
        .foregroundStyle(tone == .bad ? Theme.critT : Theme.warnT)
    }
}
