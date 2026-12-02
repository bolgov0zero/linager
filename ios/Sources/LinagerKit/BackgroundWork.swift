/// "Work in the background": while the application may use the location, iOS does not suspend it, so the open connections live on after
/// the person leaves it. The positions themselves are not read, kept or sent anywhere.

/// What iOS allows the application to do with the location.
public enum LocationAccess: Sendable, Equatable {
    case notAsked, allowed, denied
    /// The location services of the whole phone are off.
    case servicesOff
}

/// What the Settings show about the work in the background.
public enum BackgroundWorkState: Sendable, Equatable {
    case notSet, on, off, denied, servicesOff

    public init(access: LocationAccess, wanted: Bool) {
        switch access {
        case .notAsked: self = .notSet
        case .allowed: self = wanted ? .on : .off
        case .denied: self = .denied
        case .servicesOff: self = .servicesOff
        }
    }
}

/// Whether the location must be running now: only when it is allowed and wanted, and there is a connection to hold.
public func holdsInBackground(access: LocationAccess, wanted: Bool, connections: Int) -> Bool {
    access == .allowed && wanted && connections > 0
}
