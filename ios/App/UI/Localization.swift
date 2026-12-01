import ObjectiveC
import SwiftUI

/// The look of the app: the one of the phone, or light (milk) or dark (graphite) whatever the phone is set to. Remembered.
enum AppTheme: String, CaseIterable {
    case system, light, dark

    /// nil leaves the choice to the phone.
    var scheme: ColorScheme? {
        switch self {
        case .system: nil
        case .light: .light
        case .dark: .dark
        }
    }
}

/// The language of the application: the one of the phone, or Russian or English whatever the phone is set to. Remembered.
enum AppLanguage: String, CaseIterable {
    case system, ru, en

    /// The code of the language that is in use.
    var code: String {
        switch self {
        case .system: (Locale.preferredLanguages.first ?? "en").hasPrefix("ru") ? "ru" : "en"
        case .ru: "ru"
        case .en: "en"
        }
    }

    /// The other of the two languages (the button of the menu goes from one to the other).
    var next: AppLanguage { code == "ru" ? .en : .ru }

    var locale: Locale { Locale(identifier: code) }

    /// Points the strings of the application at the language. The system looks them up in the main bundle, so the bundle answers from the
    /// folder of the chosen language; the screens are built again by the caller.
    @MainActor static func apply(_ language: AppLanguage) {
        Bundle.setLanguage(language == .system ? nil : language.code)
    }
}

private nonisolated(unsafe) var languageKey: UInt8 = 0

/// The main bundle with a language of its own: it answers the lookups of strings from the `.lproj` of that language.
private final class LanguageBundle: Bundle, @unchecked Sendable {
    override func localizedString(forKey key: String, value: String?, table tableName: String?) -> String {
        if let bundle = objc_getAssociatedObject(self, &languageKey) as? Bundle {
            return bundle.localizedString(forKey: key, value: value, table: tableName)
        }
        return super.localizedString(forKey: key, value: value, table: tableName)
    }
}

extension Bundle {
    /// `nil` goes back to the language of the phone.
    static func setLanguage(_ code: String?) {
        if object_getClass(Bundle.main) != LanguageBundle.self { object_setClass(Bundle.main, LanguageBundle.self) }
        var bundle: Bundle?
        if let code, let path = Bundle.main.path(forResource: code, ofType: "lproj") { bundle = Bundle(path: path) }
        objc_setAssociatedObject(Bundle.main, &languageKey, bundle, .OBJC_ASSOCIATION_RETAIN_NONATOMIC)
    }
}
