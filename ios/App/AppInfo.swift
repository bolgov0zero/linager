import Foundation

/// The version of this build.
enum AppInfo {
    /// The whole version, with the label of a beta ("1.13.0-beta.2"): the release gives it as LinagerVersion. Without it, the
    /// numbers of the application.
    static var version: String {
        let full = value("LinagerVersion")
        return full.isEmpty ? value("CFBundleShortVersionString") : full
    }

    static var build: String { value("CFBundleVersion") }

    static func value(_ key: String) -> String { Bundle.main.object(forInfoDictionaryKey: key) as? String ?? "" }
}
