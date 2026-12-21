import Foundation

/// The sound of the computer in the Assistant (internal/assist/audio.go, app/frontend/src/lib/assistant/audio.ts): blocks of mono IMA ADPCM, 24 kHz,
/// 40 ms each. The sound is off until the person asks for it with the button; an empty block says the computer has no sound to take.
public enum AssistAudio {
    private static let steps: [Int] = [7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 21, 23, 25, 28, 31, 34, 37, 41, 45, 50, 55, 60, 66, 73, 80, 88, 97, 107, 118,
        130, 143, 157, 173, 190, 209, 230, 253, 279, 307, 337, 371, 408, 449, 494, 544, 598, 658, 724, 796, 876, 963, 1060, 1166, 1282, 1411,
        1552, 1707, 1878, 2066, 2272, 2499, 2749, 3024, 3327, 3660, 4026, 4428, 4871, 5358, 5894, 6484, 7132, 7845, 8630, 9493, 10442, 11487,
        12635, 13899, 15289, 16818, 18500, 20350, 22385, 24623, 27086, 29794, 32767]
    private static let indexMove = [-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8]

    /// The samples and the rate of a block; nil when it is not a block this version knows (another codec, channels, a cut block).
    public static func unpack(_ data: Data) -> (samples: [Int16], rate: Int)? {
        let b = [UInt8](data)
        guard b.count >= 8, b[0] == 1, b[1] == 1, b[6] <= 88 else { return nil }
        let rate = (Int(b[2]) << 8 | Int(b[3])) * 100
        guard rate >= 8000, rate <= 96000 else { return nil }
        var pred = Int(Int16(bitPattern: UInt16(b[4]) << 8 | UInt16(b[5])))
        var idx = Int(b[6])
        var out = [Int16]()
        out.reserveCapacity((b.count - 8) * 2)
        for i in 0..<(b.count - 8) * 2 {
            var code = Int(b[8 + i / 2])
            if i % 2 == 1 { code >>= 4 }
            code &= 15
            let step = steps[idx]
            var d = step >> 3
            if code & 4 != 0 { d += step }
            if code & 2 != 0 { d += step >> 1 }
            if code & 1 != 0 { d += step >> 2 }
            pred += code & 8 != 0 ? -d : d
            pred = max(-32768, min(32767, pred))
            idx = max(0, min(88, idx + indexMove[code]))
            out.append(Int16(pred))
        }
        return (out, rate)
    }
}
