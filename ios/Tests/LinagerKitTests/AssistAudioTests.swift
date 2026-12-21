import Foundation
import Testing
@testable import LinagerKit

/// The block and the samples the computer side (Go) decoded: internal/assist/testdata/audio.json, the file the decoders of the desktop application and
/// of Android read too.
private func fixture() throws -> (block: Data, rate: Int, samples: [Int16]) {
    let url = URL(fileURLWithPath: #filePath).deletingLastPathComponent().deletingLastPathComponent().deletingLastPathComponent()
        .deletingLastPathComponent().appendingPathComponent("internal/assist/testdata/audio.json")
    let obj = try JSONSerialization.jsonObject(with: Data(contentsOf: url)) as! [String: Any]
    let block = Data(base64Encoded: obj["block"] as! String)!
    return (block, obj["rate"] as! Int, (obj["samples"] as! [Int]).map { Int16($0) })
}

@Suite struct AssistAudioTests {
    @Test func aBlockDecodesToTheSamplesTheComputerSideDecodesTo() throws {
        let f = try fixture()
        let got = try #require(AssistAudio.unpack(f.block))
        #expect(got.rate == f.rate)
        #expect(got.samples == f.samples)
    }

    @Test func aBlockThatIsNotKnownIsRefused() throws {
        let f = try fixture()
        #expect(AssistAudio.unpack(Data()) == nil)
        #expect(AssistAudio.unpack(f.block.prefix(4)) == nil)
        var other = f.block
        other[0] = 9
        #expect(AssistAudio.unpack(other) == nil)
        var stereo = f.block
        stereo[1] = 2
        #expect(AssistAudio.unpack(stereo) == nil)
    }

    @Test func theSoundAndTheLockAreOffUntilAskedFor() throws {
        // the commands are JSON with the type byte first
        #expect(AssistCommand.lock(true) == Data([26]) + Data("{\"on\":true}".utf8))
        #expect(AssistCommand.audio(false) == Data([27]) + Data("{\"on\":false}".utf8))
    }

    @Test func peersTellWhoLockedTheComputer() {
        let free = Data([8]) + Data("{\"others\":[\"anna\"]}".utf8)
        #expect(AssistProtocol.event(from: free) == .peers(lockedBy: nil))
        let locked = Data([8]) + Data("{\"others\":[],\"locked\":true,\"locked_by\":\"Anna P.\"}".utf8)
        #expect(AssistProtocol.event(from: locked) == .peers(lockedBy: "Anna P."))
        let nameless = Data([8]) + Data("{\"locked\":true}".utf8)
        #expect(AssistProtocol.event(from: nameless) == .peers(lockedBy: ""))
    }

    @Test func theSoundComesAsABlockAndAnEmptyOneMeansNone() {
        #expect(AssistProtocol.event(from: Data([15, 1, 2, 3])) == .audio(Data([1, 2, 3])))
        #expect(AssistProtocol.event(from: Data([15])) == .audio(Data()))
    }

    @Test func theHelloSaysWhatTheComputerCanDo() throws {
        let hello = Data([1]) + Data("{\"w\":100,\"h\":50,\"lock\":true,\"audio\":true}".utf8)
        guard case .hello(let h) = AssistProtocol.event(from: hello) else { Issue.record("not a hello"); return }
        #expect(h.lock && h.audio)
        let old = Data([1]) + Data("{\"w\":100,\"h\":50}".utf8)
        guard case .hello(let o) = AssistProtocol.event(from: old) else { Issue.record("not a hello"); return }
        #expect(!o.lock && !o.audio)
    }
}

@Suite struct RdpSoundTests {
    @Test func theSoundOfARemoteDesktopIsOffUnlessAskedForBeforeConnecting() {
        #expect(RdpParams(username: "u", password: "p", destination: "pc:3389").sound == false)
        #expect(RdpParams(username: "u", password: "p", destination: "pc:3389", sound: true).sound)
    }
}
