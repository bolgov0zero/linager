import LinagerKit
import SwiftUI

extension View {
    /// Runs `work` now and then every `seconds` while the page is on the screen (the data of a server page stays fresh).
    func refreshing(every seconds: Double = 5, _ work: @escaping () async -> Void) -> some View {
        task {
            while !Task.isCancelled {
                await work()
                try? await Task.sleep(for: .seconds(seconds))
            }
        }
    }
}

/// What a page shows while it has nothing: the wait, or the reason with a way to try again.
struct PageStatus: View {
    let failure: LinagerError?
    let retry: () async -> Void

    var body: some View {
        if let failure {
            EmptyNote(icon: "alert", title: "srv.files.failed", action: ("common.retry", { Task { await retry() } }))
                .overlay(alignment: .bottom) { Text(failure.text()).font(.ub(13)).foregroundStyle(Theme.mute).multilineTextAlignment(.center).padding(.horizontal, 30).offset(y: 60) }
        } else {
            ProgressView().tint(Theme.mute).frame(maxWidth: .infinity, minHeight: 120).padding(.top, 40)
        }
    }
}

/// A bytes size for a page; empty for what is not known.
func sizeText(_ n: Int64) -> String { n > 0 ? Fmt.bytes(n) : "—" }

/// A row of chips to choose one thing from (the filter of a list, the order of it).
struct ToolChips<V: Hashable>: View {
    let options: [(V, LocalizedStringKey)]
    @Binding var selection: V

    var body: some View {
        ScrollView(.horizontal) {
            HStack(spacing: 8) {
                ForEach(options.indices, id: \.self) { i in
                    let on = options[i].0 == selection
                    Button {
                        withAnimation(Theme.quick) { selection = options[i].0 }
                    } label: {
                        Text(options[i].1).font(.ub(13.5)).foregroundStyle(on ? Theme.accentT : Theme.chipFg).lineLimit(1)
                            .padding(.horizontal, 12).padding(.vertical, 7)
                            .background(RoundedRectangle(cornerRadius: 13, style: .continuous).fill(on ? Theme.accentSoft : Theme.chip))
                    }
                    .buttonStyle(.plain)
                    .accessibilityAddTraits(on ? .isSelected : [])
                }
            }
            .padding(.horizontal, 20)
        }
        .scrollIndicators(.hidden)
    }
}

/// A search field inside a page.
struct InlineSearch: View {
    @Binding var text: String
    let prompt: LocalizedStringKey

    var body: some View {
        HStack(spacing: 10) {
            Icon("search", 18).foregroundStyle(Theme.mute)
            TextField("", text: $text, prompt: Text(prompt).foregroundStyle(Theme.mute))
                .font(.ub(16)).foregroundStyle(Theme.fg).tint(Theme.accent)
                .autocorrectionDisabled().textInputAutocapitalization(.never)
            if !text.isEmpty {
                Button { text = "" } label: { Icon("x", 16).foregroundStyle(Theme.mute) }.buttonStyle(.plain).accessibilityLabel(Text("common.clear"))
            }
        }
        .padding(.horizontal, 14).frame(height: 44)
        .background(Capsule(style: .continuous).fill(Theme.chip))
        .padding(.horizontal, 20)
    }
}

/// The scroll of a section: it refreshes by a pull, shows the wait or the failure while there is nothing, and leaves room for the panel at the bottom.
struct SectionScroll<Content: View>: View {
    let ready: Bool
    let failure: LinagerError?
    let retry: () async -> Void
    @Environment(Selection.self) private var selection
    @ViewBuilder let content: () -> Content

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                if ready { content() } else { PageStatus(failure: failure, retry: retry) }
            }
            .padding(.bottom, selection.on ? 130 : 110)
        }
        .scrollIndicators(.hidden)
        .scrollDismissesKeyboard(.immediately)
        .refreshable { await retry() }
    }
}

/// The few lines under a record: the first is the name, the rest are small.
struct RecordLines: View {
    let title: String
    var sub: String?
    var third: String?
    var mono = false

    var body: some View {
        VStack(alignment: .leading, spacing: 1) {
            Text(title).font(mono ? .ubMono(15.5, .medium) : .ub(16, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
            if let sub, !sub.isEmpty { Text(sub).font(.ub(12.5, .regular, relativeTo: .caption)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.middle) }
            if let third, !third.isEmpty { Text(third).font(.ub(12, .regular, relativeTo: .caption2)).foregroundStyle(Theme.mute.opacity(0.85)).lineLimit(1) }
        }
    }
}

/// How a swipeable record of a section lays itself out: the dot or nothing, the lines, what is at the end.
struct ManageRecord<Lead: View, Trail: View>: View {
    @ViewBuilder let lead: () -> Lead
    let title: String
    var sub: String?
    var third: String?
    @ViewBuilder let trail: () -> Trail

    var body: some View {
        HStack(spacing: 12) {
            lead()
            RecordLines(title: title, sub: sub, third: third)
            Spacer(minLength: 8)
            trail()
        }
        .padding(.horizontal, 12).padding(.vertical, 8)
        .frame(minHeight: 52)
        .contentShape(Rectangle())
    }
}
