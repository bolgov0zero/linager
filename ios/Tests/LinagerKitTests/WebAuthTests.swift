import Foundation
import Testing
@testable import LinagerKit

@MainActor
@Suite("Web sign-in")
struct WebAuthTests {
    /// What the web view was told, by the order of the answers.
    @MainActor
    private final class Log {
        var answers: [(name: String, disposition: URLSession.AuthChallengeDisposition, user: String?)] = []
        func answer(_ name: String) -> WebAuthAnswer {
            { [self] d, c in answers.append((name, d, c?.user)) }
        }
    }

    private func space(realm: String = "Admin", method: String = NSURLAuthenticationMethodHTTPBasic, host: String = "127.0.0.1", port: Int = 5000) -> URLProtectionSpace {
        URLProtectionSpace(host: host, port: port, protocol: "http", realm: realm, authenticationMethod: method)
    }

    @Test func thePersonIsAskedOnceAndEveryRequestGetsTheAnswer() throws {
        let auth = WebAuth(), log = Log()
        auth.handle(space(), failures: 0, port: 5000, answer: log.answer("page"))
        auth.handle(space(), failures: 0, port: 5000, answer: log.answer("style"))
        let p = try #require(auth.prompt)
        #expect(p.realm == "Admin" && !p.wrong && log.answers.isEmpty)
        auth.submit(p.id, user: "root", password: "secret")
        #expect(auth.prompt == nil)
        #expect(log.answers.map(\.name) == ["page", "style"])
        #expect(log.answers.allSatisfy { $0.disposition == .useCredential && $0.user == "root" })
        // a request that comes later is signed without a question
        auth.handle(space(), failures: 0, port: 5000, answer: log.answer("later"))
        #expect(auth.prompt == nil && log.answers.last?.user == "root")
    }

    @Test func aRefusedPasswordIsForgottenAndAskedAgain() throws {
        let auth = WebAuth(), log = Log()
        auth.handle(space(), failures: 0, port: 5000, answer: log.answer("a"))
        auth.submit(try #require(auth.prompt).id, user: "root", password: "wrong")
        auth.handle(space(), failures: 1, port: 5000, answer: log.answer("b"))
        #expect(auth.prompt?.wrong == true)
        #expect(log.answers.map(\.name) == ["a"])
    }

    @Test func digestIsAskedAsBasicIs() {
        let auth = WebAuth(), log = Log()
        auth.handle(space(method: NSURLAuthenticationMethodHTTPDigest), failures: 0, port: 5000, answer: log.answer("a"))
        #expect(auth.prompt != nil && log.answers.isEmpty)
    }

    @Test func onlyTheResourceItselfIsAsked() {
        let auth = WebAuth(), log = Log()
        auth.handle(space(host: "evil.example"), failures: 0, port: 5000, answer: log.answer("host"))
        auth.handle(space(port: 5001), failures: 0, port: 5000, answer: log.answer("port"))
        auth.handle(space(method: NSURLAuthenticationMethodNTLM), failures: 0, port: 5000, answer: log.answer("ntlm"))
        auth.handle(space(method: NSURLAuthenticationMethodServerTrust), failures: 0, port: 5000, answer: log.answer("trust"))
        #expect(auth.prompt == nil)
        #expect(log.answers.count == 4 && log.answers.allSatisfy { $0.disposition == .performDefaultHandling && $0.user == nil })
    }

    @Test func aClosedQuestionIsNotAskedAgainUntilTheNextPage() throws {
        let auth = WebAuth(), log = Log()
        auth.handle(space(), failures: 0, port: 5000, answer: log.answer("a"))
        auth.cancel(try #require(auth.prompt).id)
        auth.handle(space(), failures: 0, port: 5000, answer: log.answer("b"))
        #expect(auth.prompt == nil && log.answers.count == 2 && log.answers.allSatisfy { $0.disposition == .performDefaultHandling })
        auth.navigationStarted()
        auth.handle(space(), failures: 0, port: 5000, answer: log.answer("c"))
        #expect(auth.prompt != nil)
    }

    @Test func anotherRealmIsAskedAfterTheFirst() throws {
        let auth = WebAuth(), log = Log()
        auth.handle(space(realm: "one"), failures: 0, port: 5000, answer: log.answer("one"))
        auth.handle(space(realm: "two"), failures: 0, port: 5000, answer: log.answer("two"))
        let first = try #require(auth.prompt)
        auth.submit(first.id, user: "u", password: "p")
        let second = try #require(auth.prompt)
        #expect(second.realm == "two" && second.id != first.id && log.answers.map(\.name) == ["one"])
        // an answer to the question that is gone changes nothing
        auth.cancel(first.id)
        #expect(auth.prompt == second)
    }

    @Test func closingTheResourceLetsEveryRequestGoAndForgets() throws {
        let auth = WebAuth(), log = Log()
        auth.handle(space(), failures: 0, port: 5000, answer: log.answer("a"))
        auth.submit(try #require(auth.prompt).id, user: "u", password: "p")
        auth.handle(space(realm: "x"), failures: 0, port: 5000, answer: log.answer("b"))
        auth.reset()
        #expect(auth.prompt == nil && log.answers.last?.name == "b" && log.answers.last?.disposition == .performDefaultHandling)
        auth.handle(space(), failures: 0, port: 5000, answer: log.answer("c"))
        #expect(auth.prompt != nil)
    }
}
