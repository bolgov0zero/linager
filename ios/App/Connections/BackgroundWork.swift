import CoreLocation
import LinagerKit
import Observation
import SwiftUI
import UIKit

/// Keeps the application running in the background while there are connections or the DDNS update is on, by way of the location (UIBackgroundModes "location"):
/// iOS does not suspend an application that follows the location. The positions are thrown away as they come: nothing reads, keeps or sends
/// them. It needs the permission "While Using the App", asked from the Settings only.
@MainActor
@Observable
final class BackgroundWork: NSObject {
    private static let wantedKey = "background.wanted"

    private(set) var access: LocationAccess = .notAsked
    /// The switch of the Settings: keep the connections (on until the person turns it off).
    var wanted: Bool {
        didSet {
            UserDefaults.standard.set(wanted, forKey: Self.wantedKey)
            apply()
        }
    }
    /// The location is running now.
    @ObservationIgnored private(set) var holding = false
    @ObservationIgnored private var connections = 0
    @ObservationIgnored private var ddns = false
    @ObservationIgnored private let manager = CLLocationManager()

    var state: BackgroundWorkState { BackgroundWorkState(access: access, wanted: wanted) }

    override init() {
        wanted = UserDefaults.standard.object(forKey: Self.wantedKey) as? Bool ?? true
        super.init()
        manager.delegate = self
        // the coarsest there is: the point is only to be running, not to know where
        manager.desiredAccuracy = kCLLocationAccuracyThreeKilometers
        read(manager.authorizationStatus)
    }

    func request() { manager.requestWhenInUseAuthorization() }

    /// Looks at the permission again: it may have been changed in the Settings of iOS.
    func refresh() { read(manager.authorizationStatus) }

    func update(connections count: Int) {
        connections = count
        apply()
    }

    /// The DDNS update is on and filled in: it needs the application alive as well.
    func update(ddns on: Bool) {
        ddns = on
        apply()
    }

    /// What is held now, for the window of the Settings.
    var connectionCount: Int { connections }
    var ddnsOn: Bool { ddns }

    private func read(_ status: CLAuthorizationStatus) {
        switch status {
        case .notDetermined: access = .notAsked
        case .authorizedAlways, .authorizedWhenInUse: access = .allowed
        default:
            access = .denied
            // whether it is this application or the whole phone: asked off the main thread, as the system wants
            Task {
                let on = await Task.detached { CLLocationManager.locationServicesEnabled() }.value
                if !on, access == .denied { access = .servicesOff }
            }
        }
        apply()
    }

    private func apply() {
        let hold = holdsInBackground(access: access, wanted: wanted, connections: connections, ddns: ddns)
        guard hold != holding else { return }
        holding = hold
        if hold {
            manager.allowsBackgroundLocationUpdates = true
            manager.pausesLocationUpdatesAutomatically = false
            manager.showsBackgroundLocationIndicator = true
            manager.startUpdatingLocation()
        } else {
            manager.stopUpdatingLocation()
            manager.allowsBackgroundLocationUpdates = false
        }
    }
}

extension BackgroundWork: CLLocationManagerDelegate {
    nonisolated func locationManagerDidChangeAuthorization(_ manager: CLLocationManager) {
        let status = manager.authorizationStatus
        Task { @MainActor in self.read(status) }
    }

    /// The positions are not wanted.
    nonisolated func locationManager(_ manager: CLLocationManager, didUpdateLocations locations: [CLLocation]) {}

    nonisolated func locationManager(_ manager: CLLocationManager, didFailWithError error: Error) {}
}

/// The window "Work in the background" of the Settings: the state, what it does, and the way to allow it.
struct BackgroundWorkSheet: View {
    @Bindable var work: BackgroundWork
    @Environment(\.dismiss) private var dismiss
    @Environment(\.openURL) private var openURL

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                Text("bg.title").font(.ub(22, .bold, relativeTo: .title2)).foregroundStyle(Theme.fg)
                Spacer()
                IconButton(icon: "x", label: "common.close") { dismiss() }
            }
            .padding(.horizontal, 20).padding(.top, 18)
            ScrollView {
                VStack(alignment: .leading, spacing: 0) {
                    card
                    uses
                    if work.access == .allowed {
                        ToggleRow(title: "bg.keep", isOn: $work.wanted).padding(.horizontal, -20).padding(.bottom, 6)
                    }
                    VStack(alignment: .leading, spacing: 12) {
                        point("terminal", "bg.point.how")
                        point("shieldok", "bg.point.private")
                        point("clock", "bg.point.when")
                        point("info", "bg.point.cost")
                    }
                    .padding(.top, 8)
                }
                .padding(.horizontal, 20).padding(.vertical, 8)
            }
            .scrollBounceBehavior(.basedOnSize)
            footer.padding(.horizontal, 16).padding(.top, 8).padding(.bottom, 12)
        }
        .background(Theme.bg.ignoresSafeArea())
        .presentationDetents([.large])
        .presentationCornerRadius(30)
        .onAppear { work.refresh() }
    }

    private var look: (tone: Color, title: LocalizedStringKey, text: LocalizedStringKey) {
        switch work.state {
        case .notSet: (Theme.off, "bg.state.notSet", "bg.state.notSet.text")
        case .on: (Theme.ok, "bg.state.on", "bg.state.on.text")
        case .off: (Theme.off, "bg.state.off", "bg.state.off.text")
        case .denied: (Theme.crit, "bg.state.denied", "bg.state.denied.text")
        case .servicesOff: (Theme.crit, "bg.state.servicesOff", "bg.state.servicesOff.text")
        }
    }

    private var card: some View {
        HStack(spacing: 14) {
            Circle().fill(look.tone).frame(width: 12, height: 12)
                .background(Circle().fill(look.tone.opacity(0.16)).frame(width: 20, height: 20))
                .frame(width: 20)
            VStack(alignment: .leading, spacing: 2) {
                Text(look.title).font(.ub(16, .medium)).foregroundStyle(Theme.fg)
                Text(look.text).font(.ub(13)).foregroundStyle(Theme.fg2)
            }
            Spacer(minLength: 0)
        }
        .padding(14)
        .background(RoundedRectangle(cornerRadius: 20, style: .continuous).fill(Theme.chip))
        .padding(.bottom, 8)
        .accessibilityElement(children: .combine)
    }

    /// What the work in the background holds now: the connections and the DDNS update. One that is held is marked in green.
    private var uses: some View {
        HStack(spacing: 8) {
            useTile("terminal", "bg.use.connections", work.connectionCount > 0 ? L("bg.use.open", work.connectionCount) : L("bg.use.none"),
                    held: work.state == .on && work.connectionCount > 0)
            useTile("globe", "DDNS", L(work.ddnsOn ? "bg.use.on" : "bg.use.off"), held: work.state == .on && work.ddnsOn)
        }
        .padding(.bottom, 8)
    }

    private func useTile(_ icon: String, _ title: LocalizedStringKey, _ value: String, held: Bool) -> some View {
        VStack(alignment: .leading, spacing: 3) {
            HStack(spacing: 8) {
                Icon(icon, 15)
                Text(title).font(.ub(13))
            }
            .foregroundStyle(held ? Theme.okT : Theme.mute)
            Text(value).font(.ub(15, .medium)).foregroundStyle(Theme.fg)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(.horizontal, 14).padding(.vertical, 11)
        .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(held ? Theme.okS : .clear))
        .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(held ? Theme.ok.opacity(0.4) : Theme.line, lineWidth: 1))
        .accessibilityElement(children: .combine)
    }

    private func point(_ icon: String, _ text: LocalizedStringKey) -> some View {
        HStack(alignment: .top, spacing: 12) {
            Icon(icon, 19).foregroundStyle(Theme.accentT).padding(.top, 1)
            Text(text).font(.ub(14.5)).foregroundStyle(Theme.fg).fixedSize(horizontal: false, vertical: true)
        }
    }

    @ViewBuilder private var footer: some View {
        switch work.access {
        case .notAsked:
            PrimaryButton(title: "bg.request") { work.request() }
        case .allowed:
            SecondaryButton(title: "bg.openSettings") { openSettings() }
        case .denied, .servicesOff:
            PrimaryButton(title: "bg.openSettings") { openSettings() }
        }
    }

    private func openSettings() {
        if let url = URL(string: UIApplication.openSettingsURLString) { openURL(url) }
    }
}
