package app.linager.android.ui

import android.media.AudioAttributes
import android.media.AudioFormat
import android.media.AudioTrack
import app.linager.android.core.SoundSink
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicInteger

/** Plays the blocks of the sound of the computer through an AudioTrack, on a thread of its own: a write waits for the sound card. */
class AudioTrackSink : SoundSink {
    private val pool = Executors.newSingleThreadExecutor { Thread(it, "linager-sound").apply { isDaemon = true } }
    private val pending = AtomicInteger()
    private var track: AudioTrack? = null
    private var rate = 0

    override fun play(samples: ShortArray, rate: Int) {
        // blocks of 40 ms: past about 600 ms of waiting a block is dropped rather than played late
        if (samples.isEmpty() || pending.get() >= MAX_PENDING) return
        pending.incrementAndGet()
        pool.execute {
            try {
                write(samples, rate)
            } catch (_: Exception) {
                // the output went away (the phone changed its route): the next block opens it again
                release()
            } finally {
                pending.decrementAndGet()
            }
        }
    }

    private fun write(samples: ShortArray, newRate: Int) {
        if (track == null || rate != newRate) {
            release()
            val min = AudioTrack.getMinBufferSize(newRate, AudioFormat.CHANNEL_OUT_MONO, AudioFormat.ENCODING_PCM_16BIT)
            track = AudioTrack.Builder()
                .setAudioAttributes(AudioAttributes.Builder().setUsage(AudioAttributes.USAGE_MEDIA).setContentType(AudioAttributes.CONTENT_TYPE_MUSIC).build())
                .setAudioFormat(AudioFormat.Builder().setSampleRate(newRate).setEncoding(AudioFormat.ENCODING_PCM_16BIT).setChannelMask(AudioFormat.CHANNEL_OUT_MONO).build())
                .setBufferSizeInBytes(maxOf(min, newRate * 2 / 5))
                .setTransferMode(AudioTrack.MODE_STREAM)
                .build().also { it.play() }
            rate = newRate
        }
        track?.write(samples, 0, samples.size)
    }

    private fun release() {
        track?.release()
        track = null
        rate = 0
    }

    override fun stop() {
        pool.execute { release() }
        pool.shutdown()
    }

    private companion object {
        const val MAX_PENDING = 15
    }
}
