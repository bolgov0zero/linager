import LinagerKit
import SwiftUI

// The pieces the sheets and the pages of the administration share (users, snippets, access to the server, devices, updates).

/// The frame of a sheet: a title with a cross, a scrolling body, buttons at the bottom.
struct SheetFrame<Body: View, Footer: View>: View {
    let title: String
    var subtitle: String?
    var closable = true
    /// A step back inside the sheet: an arrow before the title.
    var back: (() -> Void)? = nil
    /// A line over the buttons.
    var note: String? = nil
    @ViewBuilder let content: Body
    @ViewBuilder let footer: Footer
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        VStack(spacing: 0) {
            HStack(spacing: 12) {
                if let back { IconButton(icon: "left", label: "acx.back", action: back) }
                Text(title).font(.ub(21, .bold, relativeTo: .title2)).foregroundStyle(Theme.fg).lineLimit(2)
                Spacer(minLength: 8)
                if closable { IconButton(icon: "x", label: "common.close") { dismiss() } }
            }
            .padding(.horizontal, 20).padding(.top, 20).padding(.bottom, 4)
            if let subtitle, !subtitle.isEmpty {
                Text(subtitle).font(.ub(13.5)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 20)
            }
            ScrollView {
                content.padding(.top, 8).padding(.bottom, 8)
            }
            .scrollIndicators(.hidden)
            .scrollDismissesKeyboard(.interactively)
            if let note {
                Text(note).font(.ub(12.5)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, 20).padding(.top, 8)
                    .overlay(alignment: .top) { Rectangle().fill(Theme.line).frame(height: 1) }
            }
            HStack(spacing: 10) { footer }
                .padding(.horizontal, 16).padding(.top, 10).padding(.bottom, 18)
        }
        .background(Theme.pop.ignoresSafeArea())
    }
}

/// A line with an icon in a sheet.
struct Point: View {
    let icon: String
    let text: String

    var body: some View {
        HStack(alignment: .top, spacing: 12) {
            Icon(icon, 18).foregroundStyle(Theme.accentT).padding(.top, 2)
            Text(text).font(.ub(14.5)).foregroundStyle(Theme.fg).fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 0)
        }
    }
}

/// A capsule at the bottom of a sheet.
struct ShortButton: View {
    let title: String
    var icon: String?
    var primary = false
    var danger = false
    var busy = false
    var enabled = true
    var fixed = false
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 8) {
                if busy { ProgressView().controlSize(.small).tint(primary ? Theme.onAccent : Theme.fg) } else if let icon { Icon(icon, 18) }
                if !title.isEmpty { Text(title).font(.ub(15.5, .medium)).lineLimit(1) }
            }
            .foregroundStyle(primary ? Theme.onAccent : (danger ? Theme.critT : Theme.fg))
            .frame(maxWidth: fixed ? 48 : .infinity).frame(height: 48)
            .background(Capsule(style: .continuous).fill(primary ? (danger ? Theme.crit : Theme.accent) : (danger ? Theme.critS : Theme.chip)))
            .opacity(enabled ? 1 : 0.45)
        }
        .buttonStyle(.plain)
        .disabled(!enabled || busy)
    }
}

/// A field of a form: a small title and the box. `lines` above one makes a box for a command; `secure` hides what is typed.
struct AdminField: View {
    let title: String
    @Binding var text: String
    var prompt = ""
    var mono = false
    var secure = false
    var lines = 1
    @FocusState private var focused: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 5) {
            Text(title).font(.ub(12)).foregroundStyle(Theme.mute).padding(.horizontal, 2)
            field
                .font(mono || lines > 1 ? .ubMono(lines > 1 ? 13.5 : 15) : .ub(15))
                .foregroundStyle(Theme.fg)
                .tint(Theme.accent)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .focused($focused)
                .padding(.horizontal, 14).padding(.vertical, lines > 1 ? 12 : 0)
                .frame(minHeight: 46, alignment: lines > 1 ? .topLeading : .leading)
                .background(RoundedRectangle(cornerRadius: 15, style: .continuous).fill(focused ? Theme.pop : Theme.chip))
                .overlay(RoundedRectangle(cornerRadius: 15, style: .continuous).strokeBorder(focused ? Theme.accent : Theme.line, lineWidth: 1))
        }
        .padding(.horizontal, 20).padding(.bottom, 12)
    }

    @ViewBuilder private var field: some View {
        let p = Text(prompt).foregroundStyle(Theme.mute)
        if secure {
            SecureField("", text: $text, prompt: p)
        } else if lines > 1 {
            TextField("", text: $text, prompt: p, axis: .vertical).lineLimit(lines...(lines + 4))
        } else {
            TextField("", text: $text, prompt: p)
        }
    }
}

/// A line of an error under a form.
struct InlineError: View {
    let text: String?

    var body: some View {
        if let text, !text.isEmpty {
            HStack(alignment: .top, spacing: 8) {
                Icon("alert", 16).padding(.top, 1)
                Text(text).font(.ub(13)).fixedSize(horizontal: false, vertical: true)
                Spacer(minLength: 0)
            }
            .foregroundStyle(Theme.critT)
            .padding(.horizontal, 20).padding(.bottom, 8)
        }
    }
}

/// A card to choose from: a title, a hint, a check on the chosen one.
struct ChoiceCard: View {
    let title: String
    var hint: String?
    let on: Bool
    let action: () -> Void

    var body: some View {
        Button {
            if !on { Haptics.choose() }
            action()
        } label: {
            HStack(spacing: 10) {
                VStack(alignment: .leading, spacing: 1) {
                    Text(title).font(.ub(14.5, .medium))
                    if let hint { Text(hint).font(.ub(12)).opacity(0.75).multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true) }
                }
                Spacer(minLength: 8)
                if on { Icon("check", 18) }
            }
            .foregroundStyle(on ? Theme.accentT : Theme.chipFg)
            .padding(.horizontal, 14).padding(.vertical, 10)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(on ? Theme.accentSoft : Theme.chip))
            .overlay(RoundedRectangle(cornerRadius: 16, style: .continuous).strokeBorder(on ? Theme.accent.opacity(0.35) : .clear, lineWidth: 1))
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
    }
}

/// A line with a check box: to pick several things from a list.
struct PickRow: View {
    let title: String
    var sub: String?
    var mono = false
    let on: Bool
    let action: () -> Void

    var body: some View {
        Button {
            Haptics.choose()
            action()
        } label: {
            HStack(spacing: 12) {
                ZStack {
                    RoundedRectangle(cornerRadius: 8, style: .continuous).fill(on ? Theme.accent : .clear)
                    RoundedRectangle(cornerRadius: 8, style: .continuous).strokeBorder(on ? Theme.accent : Theme.fg.opacity(0.2), lineWidth: 2)
                    if on { Icon("check", 14).foregroundStyle(Theme.onAccent) }
                }
                .frame(width: 24, height: 24)
                VStack(alignment: .leading, spacing: 0) {
                    Text(title).font(.ub(15)).foregroundStyle(Theme.fg).lineLimit(1)
                    if let sub, !sub.isEmpty { Text(sub).font(mono ? .ubMono(12) : .ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1) }
                }
                Spacer(minLength: 0)
            }
            .frame(minHeight: 48)
            .padding(.horizontal, 20)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
    }
}

/// An action of a sheet: an icon tile, a title, a small line.
struct ActionRow: View {
    let icon: String
    let title: String
    var sub: String?
    var danger = false
    var enabled = true
    var trailing: String?
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 12) {
                Icon(icon, 18).foregroundStyle(danger ? Theme.critT : Theme.fg2)
                    .frame(width: 34, height: 34)
                    .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(danger ? Theme.critS : Theme.chip))
                VStack(alignment: .leading, spacing: 0) {
                    Text(title).font(.ub(15)).foregroundStyle(danger ? Theme.critT : Theme.fg)
                    if let sub { Text(sub).font(.ub(12.5)).foregroundStyle(danger ? Theme.critT : Theme.mute).multilineTextAlignment(.leading) }
                }
                Spacer(minLength: 8)
                if let trailing { TextBadge(text: trailing) }
                Icon("right", 14).foregroundStyle(Theme.mute).opacity(trailing == nil && !danger ? 1 : 0)
            }
            .frame(minHeight: 52)
            .padding(.horizontal, 20)
            .contentShape(Rectangle())
            .opacity(enabled ? 1 : 0.4)
        }
        .buttonStyle(SoftPress())
        .disabled(!enabled)
    }
}

/// A chip of a row of filters: a name and a number.
struct CountChip: View {
    let title: String
    var count: Int?
    let on: Bool
    let action: () -> Void

    var body: some View {
        Button {
            if !on { Haptics.choose() }
            action()
        } label: {
            HStack(spacing: 5) {
                Text(title)
                if let count { Text("\(count)").opacity(0.7).monospacedDigit() }
            }
            .font(.ub(13)).foregroundStyle(on ? Theme.accentT : Theme.chipFg).lineLimit(1)
            .padding(.horizontal, 10).padding(.vertical, 7)
            .background(RoundedRectangle(cornerRadius: 13, style: .continuous).fill(on ? Theme.accentSoft : Theme.chip))
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
    }
}

/// Initials in a circle (or a rounded square for a device).
struct Avatar: View {
    var text: String = ""
    var icon: String?
    var off = false
    var square = false
    var tint: Color?
    var size: CGFloat = 40

    var body: some View {
        let fg = tint ?? (off ? Theme.mute : Theme.accentT)
        let bg = tint?.opacity(0.14) ?? (off ? Theme.chip : Theme.accentSoft)
        ZStack {
            if let icon { Icon(icon, size * 0.5) } else { Text(text).font(.ub(size * 0.35, .medium)) }
        }
        .foregroundStyle(fg)
        .frame(width: size, height: size)
        .background(Group {
            if square { RoundedRectangle(cornerRadius: size * 0.3, style: .continuous).fill(bg) } else { Circle().fill(bg) }
        })
    }
}

/// A box with the buttons "Add" and the like at the top of a page.
struct TopActions<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        HStack(spacing: 8) { content }.padding(.horizontal, 16).padding(.top, 10)
    }
}

/// A capsule that stands in a row of buttons at the top of a page.
struct PageButton: View {
    let title: String
    var icon: String?
    var primary = false
    var busy = false
    var fixed = false
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 8) {
                if busy { ProgressView().controlSize(.small).tint(primary ? Theme.onAccent : Theme.fg) } else if let icon { Icon(icon, 20) }
                if !title.isEmpty { Text(title).font(.ub(15.5, .medium)).lineLimit(1) }
            }
            .foregroundStyle(primary ? Theme.onAccent : Theme.fg)
            .frame(maxWidth: fixed ? nil : .infinity).frame(height: 44)
            .padding(.horizontal, fixed ? 18 : 0)
            .background(Capsule(style: .continuous).fill(primary ? Theme.accent : Theme.chip))
        }
        .buttonStyle(.plain)
        .disabled(busy)
    }
}

/// A short line of help under a block.
struct PageNote: View {
    let text: String

    var body: some View {
        Text(text).font(.ub(13)).foregroundStyle(Theme.mute).fixedSize(horizontal: false, vertical: true)
            .frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 20).padding(.top, 6)
    }
}

/// The text of an error of the server for a person.
func adminErrorText(_ error: Error) -> String {
    (error as? LinagerError)?.text() ?? error.localizedDescription
}

/// A question that a sheet leaves to its page: the sheet goes down and the page asks (the popovers of the application are under a sheet).
struct AdminAsk {
    let title: String
    var message: String?
    let button: String
    var destructive = true
    let run: () -> Void
}
