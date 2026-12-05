package app.linager.android.core

// Argon2id (RFC 9106, version 0x13), the key derivation of the vault of the keys. Written here, as on the iPhone (ios/Sources/LinagerKit/
// Argon2.swift): Android has none, and a library for it would be one more thing in the application to trust. It is checked against the vectors
// that the code of the desktop application (@noble/hashes) gives.

/** BLAKE2b (RFC 7693) without a key, for the lengths Argon2 needs (1 to 64 bytes). */
object Blake2b {
    private val IV = longArrayOf(
        0x6a09e667f3bcc908uL.toLong(), 0xbb67ae8584caa73buL.toLong(), 0x3c6ef372fe94f82buL.toLong(), 0xa54ff53a5f1d36f1uL.toLong(),
        0x510e527fade682d1uL.toLong(), 0x9b05688c2b3e6c1fuL.toLong(), 0x1f83d9abfb41bd6buL.toLong(), 0x5be0cd19137e2179uL.toLong(),
    )

    private val SIGMA = arrayOf(
        intArrayOf(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15),
        intArrayOf(14, 10, 4, 8, 9, 15, 13, 6, 1, 12, 0, 2, 11, 7, 5, 3),
        intArrayOf(11, 8, 12, 0, 5, 2, 15, 13, 10, 14, 3, 6, 7, 1, 9, 4),
        intArrayOf(7, 9, 3, 1, 13, 12, 11, 14, 2, 6, 5, 10, 4, 0, 15, 8),
        intArrayOf(9, 0, 5, 7, 2, 4, 10, 15, 14, 1, 11, 12, 6, 8, 3, 13),
        intArrayOf(2, 12, 6, 10, 0, 11, 8, 3, 4, 13, 7, 5, 15, 14, 1, 9),
        intArrayOf(12, 5, 1, 15, 14, 13, 4, 10, 0, 7, 6, 3, 9, 2, 8, 11),
        intArrayOf(13, 11, 7, 14, 12, 1, 3, 9, 5, 0, 15, 4, 8, 6, 2, 10),
        intArrayOf(6, 15, 14, 9, 11, 3, 0, 8, 12, 2, 13, 7, 1, 4, 10, 5),
        intArrayOf(10, 2, 8, 4, 7, 6, 1, 5, 15, 11, 9, 14, 3, 12, 13, 0),
    )

    private fun compress(h: LongArray, block: LongArray, t: Long, last: Boolean) {
        val v = LongArray(16)
        h.copyInto(v)
        IV.copyInto(v, 8)
        v[12] = v[12] xor t
        if (last) v[14] = v[14].inv()
        fun g(a: Int, b: Int, c: Int, d: Int, x: Long, y: Long) {
            v[a] = v[a] + v[b] + x
            v[d] = java.lang.Long.rotateRight(v[d] xor v[a], 32)
            v[c] = v[c] + v[d]
            v[b] = java.lang.Long.rotateRight(v[b] xor v[c], 24)
            v[a] = v[a] + v[b] + y
            v[d] = java.lang.Long.rotateRight(v[d] xor v[a], 16)
            v[c] = v[c] + v[d]
            v[b] = java.lang.Long.rotateRight(v[b] xor v[c], 63)
        }
        for (r in 0 until 12) {
            val s = SIGMA[r % 10]
            g(0, 4, 8, 12, block[s[0]], block[s[1]])
            g(1, 5, 9, 13, block[s[2]], block[s[3]])
            g(2, 6, 10, 14, block[s[4]], block[s[5]])
            g(3, 7, 11, 15, block[s[6]], block[s[7]])
            g(0, 5, 10, 15, block[s[8]], block[s[9]])
            g(1, 6, 11, 12, block[s[10]], block[s[11]])
            g(2, 7, 8, 13, block[s[12]], block[s[13]])
            g(3, 4, 9, 14, block[s[14]], block[s[15]])
        }
        for (i in 0 until 8) h[i] = h[i] xor v[i] xor v[i + 8]
        v.fill(0)
    }

    /** The hash of `data`, `length` bytes long (1..64). */
    fun hash(data: ByteArray, length: Int): ByteArray {
        require(length in 1..64)
        val h = IV.copyOf()
        h[0] = h[0] xor 0x01010000L xor length.toLong()
        val blocks = maxOf(1, (data.size + 127) / 128)
        val words = LongArray(16)
        for (i in 0 until blocks) {
            words.fill(0)
            val start = i * 128
            for (k in 0 until minOf(128, data.size - start)) words[k / 8] = words[k / 8] or ((data[start + k].toLong() and 0xff) shl (8 * (k % 8)))
            val last = i == blocks - 1
            compress(h, words, (if (last) data.size else (i + 1) * 128).toLong(), last)
        }
        words.fill(0)
        return ByteArray(length) { (h[it / 8] ushr (8 * (it % 8))).toByte() }
    }
}

object Argon2id {
    private const val WORDS = 128 // a block is 1024 bytes

    private fun le32(v: Int) = byteArrayOf(v.toByte(), (v ushr 8).toByte(), (v ushr 16).toByte(), (v ushr 24).toByte())

    /** H' of the RFC: a hash of any length. */
    private fun longHash(input: ByteArray, length: Int): ByteArray {
        val prefix = le32(length) + input
        if (length <= 64) return Blake2b.hash(prefix, length)
        val r = (length + 31) / 32 - 2
        val out = ByteArray(length)
        var v = Blake2b.hash(prefix, 64)
        v.copyInto(out, 0, 0, 32)
        for (i in 1 until r) {
            v = Blake2b.hash(v, 64)
            v.copyInto(out, i * 32, 0, 32)
        }
        Blake2b.hash(v, length - 32 * r).copyInto(out, 32 * r)
        return out
    }

    /** a + b + 2 * lo(a) * lo(b): the multiplication that makes the compression function hard to run on cheap hardware. */
    @Suppress("NOTHING_TO_INLINE")
    private inline fun blamka(a: Long, b: Long): Long = a + b + 2 * (a and 0xffffffffL) * (b and 0xffffffffL)

    private fun mix(v: LongArray, a: Int, b: Int, c: Int, d: Int) {
        var va = v[a]
        var vb = v[b]
        var vc = v[c]
        var vd = v[d]
        va = blamka(va, vb)
        vd = java.lang.Long.rotateRight(vd xor va, 32)
        vc = blamka(vc, vd)
        vb = java.lang.Long.rotateRight(vb xor vc, 24)
        va = blamka(va, vb)
        vd = java.lang.Long.rotateRight(vd xor va, 16)
        vc = blamka(vc, vd)
        vb = java.lang.Long.rotateRight(vb xor vc, 63)
        v[a] = va
        v[b] = vb
        v[c] = vc
        v[d] = vd
    }

    /** The permutation P on sixteen words of `v`. */
    private fun permute(v: LongArray, i0: Int, i1: Int, i2: Int, i3: Int, i4: Int, i5: Int, i6: Int, i7: Int,
                        i8: Int, i9: Int, i10: Int, i11: Int, i12: Int, i13: Int, i14: Int, i15: Int) {
        mix(v, i0, i4, i8, i12)
        mix(v, i1, i5, i9, i13)
        mix(v, i2, i6, i10, i14)
        mix(v, i3, i7, i11, i15)
        mix(v, i0, i5, i10, i15)
        mix(v, i1, i6, i11, i12)
        mix(v, i2, i7, i8, i13)
        mix(v, i3, i4, i9, i14)
    }

    /** next = G(prev, ref), xored into the old content of `next` when `withXor` (the later passes). `r` and `z` are the room to work in. */
    private fun fill(
        prev: LongArray, prevAt: Int, ref: LongArray, refAt: Int, next: LongArray, nextAt: Int, withXor: Boolean, r: LongArray, z: LongArray,
    ) {
        for (i in 0 until WORDS) r[i] = ref[refAt + i] xor prev[prevAt + i]
        r.copyInto(z)
        // P over the eight rows of sixteen words, then over the eight "columns" of two words from each row
        for (row in 0 until 8) {
            val s = row * 16
            permute(z, s, s + 1, s + 2, s + 3, s + 4, s + 5, s + 6, s + 7, s + 8, s + 9, s + 10, s + 11, s + 12, s + 13, s + 14, s + 15)
        }
        for (column in 0 until 8) {
            val s = column * 2
            permute(z, s, s + 1, s + 16, s + 17, s + 32, s + 33, s + 48, s + 49, s + 64, s + 65, s + 80, s + 81, s + 96, s + 97, s + 112, s + 113)
        }
        for (i in 0 until WORDS) {
            val value = z[i] xor r[i]
            next[nextAt + i] = if (withXor) next[nextAt + i] xor value else value
        }
    }

    /**
     * The tag of a password. Null when the parameters are not possible (the file of the vault limits them before this). `memoryKiB` is m,
     * `iterations` t, `parallelism` p (the lanes are filled one after another here: the result is the same). Throws OutOfMemoryError when
     * the phone has no room for the memory asked for.
     */
    fun hash(password: ByteArray, salt: ByteArray, iterations: Int, memoryKiB: Int, parallelism: Int, length: Int = 32): ByteArray? {
        val t = iterations
        val m = memoryKiB
        val p = parallelism
        if (t < 1 || p < 1 || p > 255 || m < 8 * p || length < 4 || salt.size < 8 || m > 1 shl 20) return null
        val total = 4 * p * (m / (4 * p))
        val laneLength = total / p
        val segment = laneLength / 4

        var h0Input = byteArrayOf()
        for (v in intArrayOf(p, length, m, t, 0x13, 2)) h0Input += le32(v)
        h0Input += le32(password.size) + password
        h0Input += le32(salt.size) + salt
        h0Input += le32(0) // no secret
        h0Input += le32(0) // no associated data
        val h0 = Blake2b.hash(h0Input, 64)
        h0Input.fill(0)

        val memory = LongArray(total * WORDS)
        val r = LongArray(WORDS)
        val z = LongArray(WORDS)
        val zero = LongArray(WORDS)
        val input = LongArray(WORDS)
        val addresses = LongArray(WORDS)
        try {
            // the first two blocks of every lane
            for (lane in 0 until p) {
                for (k in 0 until 2) {
                    val bytes = longHash(h0 + le32(k) + le32(lane), 1024)
                    val at = (lane * laneLength + k) * WORDS
                    for (i in 0 until WORDS) {
                        var w = 0L
                        for (j in 0 until 8) w = w or ((bytes[i * 8 + j].toLong() and 0xff) shl (8 * j))
                        memory[at + i] = w
                    }
                }
            }

            fun nextAddresses() {
                input[6]++
                fill(zero, 0, input, 0, addresses, 0, false, r, z)
                fill(zero, 0, addresses, 0, addresses, 0, false, r, z)
            }

            for (pass in 0 until t) {
                for (slice in 0 until 4) {
                    for (lane in 0 until p) {
                        // the first half of the first pass takes its references from a counter, the rest from the data (the "i" of Argon2id)
                        val independent = pass == 0 && slice < 2
                        var first = 0
                        if (independent) {
                            input.fill(0)
                            input[0] = pass.toLong()
                            input[1] = lane.toLong()
                            input[2] = slice.toLong()
                            input[3] = total.toLong()
                            input[4] = t.toLong()
                            input[5] = 2
                        }
                        if (pass == 0 && slice == 0) {
                            first = 2
                            if (independent) nextAddresses()
                        }
                        var current = lane * laneLength + slice * segment + first
                        var previous = if (current % laneLength == 0) current + laneLength - 1 else current - 1
                        for (index in first until segment) {
                            if (current % laneLength == 1) previous = current - 1
                            val pseudo = if (independent) {
                                if (index % WORDS == 0) nextAddresses()
                                addresses[index % WORDS]
                            } else {
                                memory[previous * WORDS]
                            }
                            val refLane = if (pass == 0 && slice == 0) lane else ((pseudo ushr 32) % p).toInt()
                            val same = refLane == lane
                            // the area of the lane the reference may point into
                            val area = if (pass == 0) {
                                if (slice == 0) index - 1 else if (same) slice * segment + index - 1 else slice * segment + (if (index == 0) -1 else 0)
                            } else if (same) {
                                laneLength - segment + index - 1
                            } else {
                                laneLength - segment + (if (index == 0) -1 else 0)
                            }
                            var rel = pseudo and 0xffffffffL
                            rel = (rel * rel) ushr 32
                            val relative = area.toLong() - 1 - ((area.toLong() * rel) ushr 32)
                            val start = if (pass == 0 || slice == 3) 0 else (slice + 1) * segment
                            val absolute = ((start + relative) % laneLength).toInt()
                            fill(memory, previous * WORDS, memory, (laneLength * refLane + absolute) * WORDS, memory, current * WORDS, pass != 0, r, z)
                            current++
                            previous++
                        }
                    }
                }
            }

            // the tag: the last blocks of the lanes xored together, hashed
            val last = LongArray(WORDS)
            for (lane in 0 until p) {
                val at = (lane * laneLength + laneLength - 1) * WORDS
                for (i in 0 until WORDS) last[i] = last[i] xor memory[at + i]
            }
            val bytes = ByteArray(1024) { (last[it / 8] ushr (8 * (it % 8))).toByte() }
            val tag = longHash(bytes, length)
            bytes.fill(0)
            last.fill(0)
            return tag
        } finally {
            // the memory held the material of the key
            memory.fill(0)
            r.fill(0)
            z.fill(0)
            h0.fill(0)
        }
    }
}
