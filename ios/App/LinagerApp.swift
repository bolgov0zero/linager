import LinagerKit
import SwiftUI

@main
struct LinagerApp: App {
    #if DEBUG
    @State private var model = ProcessInfo.processInfo.environment["LINAGER_DEMO"] != nil ? AppModel.demo() : AppModel()
    #else
    @State private var model = AppModel()
    #endif
    @State private var lock = LockModel()
    @State private var vault = VaultModel()
    @Environment(\.scenePhase) private var phase
    @AppStorage("app.theme") private var theme: AppTheme = .system
    @AppStorage("app.language") private var language: AppLanguage = .system
    @UIApplicationDelegateAdaptor(AppDelegate.self) private var appDelegate

    var body: some Scene {
        WindowGroup {
            RootView()
                .id(language)
                .environment(\.locale, language.locale)
                .tint(Theme.accent)
                .environment(model)
                .environment(lock)
                .environment(vault)
                .preferredColorScheme(theme.scheme)
                .onChange(of: language) { _, new in AppLanguage.apply(new) }
                .task {
                    AppLanguage.apply(language)
                    vault.appLockOn = lock.enabled
                    DdnsModel.shared.inBackground = { UIApplication.shared.applicationState == .background }
                    DdnsModel.shared.start()
                    await model.launch()
                }
                .onChange(of: lock.enabled) { _, on in vault.appLockOn = on }
                // the person got into the application by the face: the keys open by themselves
                .onChange(of: lock.locked) { _, locked in
                    if !locked { Task { await vault.autoOpen(context: lock.authenticated) } }
                }
                .onChange(of: phase) { _, new in
                    lock.phaseChanged(new)
                    vault.scenePhaseChanged(new)
                    switch new {
                    case .active:
                        model.startLive()
                        DdnsModel.shared.becameActive()
                    case .background: model.stopLive()
                    default: break
                    }
                }
        }
    }
}
