package app.linager.android.core

/**
 * The sound of the computer in the Assistant (internal/assist/audio.go, ios/Sources/LinagerKit/AssistAudio.swift): blocks of mono IMA ADPCM, 24 kHz,
 * 40 ms each. The sound is off until the person asks for it with the button; an empty block says the computer has no sound to take.
 */
object AssistAudio {
    class Block(val samples: ShortArray, val rate: Int)

    private val STEPS = intArrayOf(7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 21, 23, 25, 28, 31, 34, 37, 41, 45, 50, 55, 60, 66, 73, 80, 88, 97, 107, 118,
        130, 143, 157, 173, 190, 209, 230, 253, 279, 307, 337, 371, 408, 449, 494, 544, 598, 658, 724, 796, 876, 963, 1060, 1166, 1282, 1411,
        1552, 1707, 1878, 2066, 2272, 2499, 2749, 3024, 3327, 3660, 4026, 4428, 4871, 5358, 5894, 6484, 7132, 7845, 8630, 9493, 10442, 11487,
        12635, 13899, 15289, 16818, 18500, 20350, 22385, 24623, 27086, 29794, 32767)
    private val INDEX_MOVE = intArrayOf(-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8)

    /** The samples and the rate of a block; null when it is not a block this version knows (another codec, channels, a cut block). */
    fun unpack(data: ByteArray, from: Int = 0): Block? {
        fun u8(o: Int) = data[from + o].toInt() and 0xff
        if (data.size - from < 8 || u8(0) != 1 || u8(1) != 1 || u8(6) > 88) return null
        val rate = ((u8(2) shl 8) or u8(3)) * 100
        if (rate !in 8000..96000) return null
        var pred = ((u8(4) shl 8) or u8(5)).toShort().toInt()
        var idx = u8(6)
        val n = (data.size - from - 8) * 2
        val out = ShortArray(n)
        for (i in 0 until n) {
            var code = u8(8 + i / 2)
            if (i % 2 == 1) code = code shr 4
            code = code and 15
            val step = STEPS[idx]
            var d = step shr 3
            if (code and 4 != 0) d += step
            if (code and 2 != 0) d += step shr 1
            if (code and 1 != 0) d += step shr 2
            pred += if (code and 8 != 0) -d else d
            pred = pred.coerceIn(-32768, 32767)
            idx = (idx + INDEX_MOVE[code]).coerceIn(0, 88)
            out[i] = pred.toShort()
        }
        return Block(out, rate)
    }
}

/** Where the sound is played (the application gives the real one; a test gives a list). `play` may be called from any thread. */
interface SoundSink {
    fun play(samples: ShortArray, rate: Int)
    fun stop()
}
