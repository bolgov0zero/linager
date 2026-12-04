import Foundation
import Testing
@testable import LinagerKit

@Suite("Check of a newer application")
struct AppUpdateTests {
    private static func release(_ tag: String, prerelease: Bool = false, draft: Bool = false, asset: String = AppUpdate.asset) -> String {
        #"{"tag_name":"\#(tag)","prerelease":\#(prerelease),"draft":\#(draft),"body":"- Fix: one\r\n- New: two\r\n","assets":[{"name":"\#(asset)"}]}"#
    }

    /// GitHub as the check sees it: the newest stable release (404 when there is none) and the list.
    private static func github(latest: String?, list: [String] = []) -> AppUpdate.Fetch {
        { url in
            if url.path.hasSuffix("/latest") { return latest.map { (Data($0.utf8), 200) } ?? (Data(), 404) }
            return (Data("[\(list.joined(separator: ","))]".utf8), 200)
        }
    }

    @Test func versionsAreOrderedAsTheDesktopOrdersThem() {
        let order = ["1.12.5", "1.12.6-beta.1", "1.12.6-beta.9", "1.12.6-beta.11", "1.12.6", "1.13.0", "2.0.0"]
        let versions = order.compactMap { AppVersion($0) }
        #expect(versions.count == order.count)
        #expect(versions.shuffled().sorted().map(\.description) == order)
        #expect(AppVersion("v1.2.3")?.description == "1.2.3")
        #expect(AppVersion("dev") == nil && AppVersion("1.2") == nil && AppVersion("1.2.x") == nil)
    }

    @Test func aStableBuildIsToldAboutANewerStableRelease() async throws {
        let found = try await AppUpdate.check(current: "1.12.5", fetch: Self.github(latest: Self.release("v1.12.6")))
        #expect(found == AppRelease(version: "1.12.6", notes: "- Fix: one\n- New: two"))
    }

    @Test func theSameOrAnOlderReleaseIsNotOffered() async throws {
        let same = try await AppUpdate.check(current: "1.12.6", fetch: Self.github(latest: Self.release("v1.12.6")))
        let older = try await AppUpdate.check(current: "1.13.0", fetch: Self.github(latest: Self.release("v1.12.6")))
        let none = try await AppUpdate.check(current: "1.12.6", fetch: Self.github(latest: nil))
        #expect(same == nil && older == nil && none == nil)
    }

    @Test func aReleaseWithoutTheApplicationIsNotOffered() async throws {
        let found = try await AppUpdate.check(current: "1.12.5", fetch: Self.github(latest: Self.release("v1.12.6", asset: "linager_linux_amd64")))
        #expect(found == nil)
    }

    @Test func aStableBuildDoesNotSeeBetasAndABetaBuildDoes() async throws {
        let github = Self.github(latest: Self.release("v1.12.5"), list: [
            Self.release("v1.13.0-beta.2", prerelease: true), Self.release("v1.13.0-beta.3", prerelease: true, draft: true), Self.release("v1.13.0-beta.1", prerelease: true),
        ])
        let stable = try await AppUpdate.check(current: "1.12.5", fetch: github)
        let beta = try await AppUpdate.check(current: "1.13.0-beta.1", fetch: github)
        #expect(stable == nil)
        #expect(beta?.version == "1.13.0-beta.2")
    }

    @Test func aBetaBuildIsToldAboutTheStableReleaseThatFollows() async throws {
        let found = try await AppUpdate.check(current: "1.13.0-beta.2", fetch: Self.github(latest: Self.release("v1.13.0")))
        #expect(found?.version == "1.13.0")
    }

    @Test func aRefusalOfGitHubIsAFailureNotAnAnswer() async {
        await #expect(throws: (any Error).self) {
            _ = try await AppUpdate.check(current: "1.12.5", fetch: { _ in (Data("{}".utf8), 403) })
        }
    }
}
