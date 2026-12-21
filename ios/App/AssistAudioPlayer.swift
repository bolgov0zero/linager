import AVFoundation
import Foundation

/// Plays the blocks of the sound of the computer (`AssistAudio.unpack`) one after another. It is created when the person turns the sound on and
/// closed when they turn it off, the connection ends or the screen is left.
@MainActor
final class AssistAudioPlayer {
    private let engine = AVAudioEngine()
    private let node = AVAudioPlayerNode()
    private var rate = 0
    private var channelCount = 0
    private var queued = 0
    private var attached = false
    /// Blocks of 40 ms waiting to be played: past this much (about 600 ms) a block is dropped rather than played late.
    private static let maxQueued = 15

    /// Opens the sound output; false when the system refuses it.
    func start() -> Bool {
        do {
            // an explicit sound that the person asked for: it plays through the silent switch too, as a call would
            try AVAudioSession.sharedInstance().setCategory(.playback, mode: .default)
            try AVAudioSession.sharedInstance().setActive(true)
            return true
        } catch {
            return false
        }
    }

    /// A block of 16-bit little endian samples, interleaved by channels (the sound of a remote desktop).
    func play(pcm: Data, rate: Int, channels: Int) {
        let n = pcm.count / 2
        guard channels >= 1, channels <= 2, n >= channels else { return }
        var samples = [Int16](repeating: 0, count: n)
        pcm.withUnsafeBytes { raw in
            for i in 0..<n { samples[i] = Int16(bitPattern: UInt16(raw[2 * i]) | UInt16(raw[2 * i + 1]) << 8) }
        }
        play(samples, rate: rate, channels: channels)
    }

    func play(_ samples: [Int16], rate newRate: Int, channels: Int = 1) {
        guard !samples.isEmpty, let format = AVAudioFormat(commonFormat: .pcmFormatFloat32, sampleRate: Double(newRate), channels: AVAudioChannelCount(channels), interleaved: false) else { return }
        if rate != newRate || channelCount != channels {
            node.stop()
            engine.stop()
            if !attached {
                engine.attach(node)
                attached = true
            }
            engine.disconnectNodeOutput(node)
            engine.connect(node, to: engine.mainMixerNode, format: format)
            engine.prepare()
            guard (try? engine.start()) != nil else { return }
            rate = newRate
            channelCount = channels
            queued = 0
        }
        if queued >= Self.maxQueued { return }
        let frames = samples.count / channels
        guard frames > 0, let buffer = AVAudioPCMBuffer(pcmFormat: format, frameCapacity: AVAudioFrameCount(frames)), let data = buffer.floatChannelData else { return }
        buffer.frameLength = AVAudioFrameCount(frames)
        for c in 0..<channels {
            for i in 0..<frames { data[c][i] = Float(samples[i * channels + c]) / 32768 }
        }
        queued += 1
        node.scheduleBuffer(buffer) { [weak self] in
            Task { @MainActor in self?.queued = max(0, (self?.queued ?? 1) - 1) }
        }
        if !node.isPlaying { node.play() }
    }

    func stop() {
        node.stop()
        engine.stop()
        rate = 0
        queued = 0
        try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
    }
}
