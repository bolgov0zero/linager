import LinagerKit
import SwiftUI

// The sections of the page of a server sit in a narrow panel of icons that lies under the page: a swipe from the left edge to the right (or the
// button next to the cross) moves the page aside and shows it. There is no bar at the bottom.

/// The sections of the page of a server, in the order of the panel.
enum ServerSection: String, CaseIterable, Hashable {
    case overview, metrics, files, services, processes, docker, logs, disk, updates

    var symbol: String {
        switch self {
        case .overview: "gauge.with.dots.needle.50percent"
        case .metrics: "chart.xyaxis.line"
        case .files: "folder"
        case .services: "gearshape.2"
        case .processes: "cpu"
        case .docker: "shippingbox"
        case .logs: "doc.text"
        case .disk: "internaldrive"
        case .updates: "arrow.up.circle"
        }
    }

    var title: LocalizedStringKey {
        switch self {
        case .overview: "srv.overview"
        case .metrics: "srv.metrics"
        case .files: "srv.files"
        default: LocalizedStringKey("srv.sec." + rawValue)
        }
    }

    /// The pages of management are the ones that an agent has as a module and that an operator is given as a right.
    var isManage: Bool { self != .overview && self != .metrics && self != .files }

    /// The module of the agent behind the page.
    func module(windows: Bool) -> String { self == .updates ? (windows ? "winupdate" : "apt") : rawValue }
    /// The right of an operator that opens the page.
    var right: String { self == .updates ? "apt" : rawValue }
    /// A Windows computer has four of the pages (services, processes, disk, Windows Update); Docker and the journal are the matter of a Linux server.
    func offered(onWindows: Bool) -> Bool { !onWindows || self == .services || self == .processes || self == .disk || self == .updates }
    /// What an agent that does not report its modules (an old one) is trusted to have.
    var knownByOldAgents: Bool { self == .services || self == .processes || self == .logs || self == .updates }
}

/// The number on an icon of the panel (packages to update, images to update).
struct RailBadge: Equatable {
    var count: Int
    var color: Color
}

/// A way to connect that the panel offers (it opens a session, not a section).
struct RailAction: Identifiable {
    let id: String
    let symbol: String
    let title: LocalizedStringKey
    let enabled: Bool
    let run: () -> Void
}

/// The slide of the page: smooth, with no bounce.
let railAnimation: Animation = .smooth(duration: 0.3)

/// The width of the panel: an icon of 48 points and the room around it.
let railWidth: CGFloat = 68

/// The panel: only icons, no captions (the name is the accessibility label and what the long press shows).
struct ServerRail: View {
    let sections: [ServerSection]
    let selection: ServerSection
    let connect: [RailAction]
    let badges: [ServerSection: RailBadge]
    let select: (ServerSection) -> Void

    var body: some View {
        ScrollView(showsIndicators: false) {
            VStack(spacing: 6) {
                ForEach(sections.filter { !$0.isManage }, id: \.self) { sectionButton($0) }
                if !connect.isEmpty {
                    separator
                    ForEach(connect) { a in
                        Button(action: a.run) { icon(a.symbol, selected: false, badge: nil) }
                            .buttonStyle(.plain)
                            .disabled(!a.enabled)
                            .opacity(a.enabled ? 1 : 0.35)
                            .accessibilityLabel(Text(a.title))
                    }
                }
                let manage = sections.filter(\.isManage)
                if !manage.isEmpty {
                    separator
                    ForEach(manage, id: \.self) { sectionButton($0) }
                }
            }
            .padding(.vertical, 8)
            .frame(maxWidth: .infinity)
        }
        .frame(width: railWidth)
    }

    private var separator: some View {
        Capsule().fill(Color.secondary.opacity(0.3)).frame(width: 22, height: 2).padding(.vertical, 4)
    }

    private func sectionButton(_ s: ServerSection) -> some View {
        let badge = badges[s]
        return Button { select(s) } label: { icon(s.symbol, selected: s == selection, badge: badge) }
            .buttonStyle(.plain)
            .accessibilityLabel(Text(s.title))
            .accessibilityValue(badge.map { Text("\($0.count)") } ?? Text(verbatim: ""))
            .accessibilityAddTraits(s == selection ? .isSelected : [])
    }

    private func icon(_ symbol: String, selected: Bool, badge: RailBadge?) -> some View {
        Image(systemName: symbol)
            .font(.system(size: 20, weight: .regular))
            .foregroundStyle(selected ? Color.accentColor : Color.primary)
            .frame(width: 48, height: 48)
            .background(selected ? Color.accentColor.opacity(0.16) : Color.clear, in: RoundedRectangle(cornerRadius: 14, style: .continuous))
            .overlay(alignment: .topTrailing) {
                if let badge, badge.count > 0 {
                    Text(badge.count > 99 ? "99+" : "\(badge.count)")
                        .font(.system(size: 11, weight: .bold, design: .rounded))
                        .monospacedDigit()
                        .foregroundStyle(.white)
                        .padding(.horizontal, 5)
                        .frame(minWidth: 18, minHeight: 18)
                        .background(badge.color, in: Capsule())
                        .offset(x: 4, y: -2)
                }
            }
            .contentShape(Rectangle())
    }
}

// MARK: the button next to the cross

private struct RailKey: EnvironmentKey { nonisolated(unsafe) static var defaultValue: (() -> Void)? = nil }

extension EnvironmentValues {
    /// Opens the panel of the sections (nil: the screen has no panel). The toolbars of the sections show a button for it.
    var serverRail: (() -> Void)? {
        get { self[RailKey.self] }
        set { self[RailKey.self] = newValue }
    }
}

/// The button of the toolbar that opens the panel.
struct RailButton: View {
    @Environment(\.serverRail) private var rail

    var body: some View {
        if let rail {
            Button(action: rail) { Image(systemName: "sidebar.leading") }
                .accessibilityLabel(Text("srv.rail"))
        }
    }
}

// MARK: the page over the panel

/// The page that moves aside from the panel. `open` is the state at rest; while a finger drags the page `drag` is how far it has gone.
struct RailDrawer<Page: View>: View {
    @Binding var open: Bool
    /// Whether a swipe may open the panel now (not inside a folder of the files, where the same swipe goes back one folder).
    let swipeOpens: Bool
    let rail: ServerRail
    @ViewBuilder let page: () -> Page

    @State private var drag: CGFloat = 0
    @State private var phase = Phase.undecided

    private enum Phase { case undecided, tracking, ignored }

    /// The swipe starts within this distance of the left edge.
    private static var edge: CGFloat { 90 }

    /// 0 closed, 1 open.
    private var progress: CGFloat { min(1, max(0, ((open ? railWidth : 0) + drag) / railWidth)) }

    var body: some View {
        // The page stays the root view, as the system draws it: it fills the whole screen (a stack inside a ZStack is laid out in the safe area
        // only, and a clip cuts its bars). It only slides to the right; the panel is its background, which the slide uncovers.
        page()
            .overlay {
                // an open panel: the page is a lid, a tap on it closes the panel (the lid moves with the page, it never covers the panel)
                if open { Color.clear.contentShape(Rectangle()).onTapGesture { move(to: false) } }
            }
            .shadow(color: .black.opacity(0.2 * Double(progress)), radius: 10, x: -1)
            .offset(x: railWidth * progress)
            .background(alignment: .leading) {
                ZStack(alignment: .leading) {
                    Color(.secondarySystemBackground).ignoresSafeArea()
                    rail
                        .opacity(Double(progress))
                        .accessibilityHidden(!open)
                }
            }
            .simultaneousGesture(swipe)
    }

    private func move(to value: Bool) {
        withAnimation(railAnimation) {
            open = value
            drag = 0
        }
    }

    private var swipe: some Gesture {
        DragGesture(minimumDistance: 10)
            .onChanged { v in
                if phase == .undecided {
                    let horizontal = abs(v.translation.width) > abs(v.translation.height) * 1.5
                    if open {
                        phase = horizontal && v.translation.width < 0 ? .tracking : .ignored
                    } else {
                        phase = horizontal && v.translation.width > 0 && v.startLocation.x < Self.edge && swipeOpens ? .tracking : .ignored
                    }
                }
                if phase == .tracking { drag = v.translation.width }
            }
            .onEnded { v in
                defer { phase = .undecided }
                guard phase == .tracking else { return }
                let end = (open ? railWidth : 0) + v.predictedEndTranslation.width * 0.4 + v.translation.width * 0.6
                move(to: end > railWidth / 2)
            }
    }
}
