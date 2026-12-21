// The sound of the computer in the Assistant: the blocks of MSG_AUDIO (mono IMA ADPCM, see internal/assist/audio.go) are decoded and played
// with Web Audio. The sound is off until the person asks for it with the button; nothing is played and nothing is requested before.

const STEPS = [7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 21, 23, 25, 28, 31, 34, 37, 41, 45, 50, 55, 60, 66, 73, 80, 88, 97, 107, 118,
  130, 143, 157, 173, 190, 209, 230, 253, 279, 307, 337, 371, 408, 449, 494, 544, 598, 658, 724, 796, 876, 963, 1060, 1166, 1282, 1411,
  1552, 1707, 1878, 2066, 2272, 2499, 2749, 3024, 3327, 3660, 4026, 4428, 4871, 5358, 5894, 6484, 7132, 7845, 8630, 9493, 10442, 11487,
  12635, 13899, 15289, 16818, 18500, 20350, 22385, 24623, 27086, 29794, 32767];
const INDEX = [-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8];

/** The samples and the rate of a block; null when it is not a block this version knows (another codec, channels, a cut block). */
export function unpackAudio(data: Uint8Array): { samples: Int16Array; rate: number } | null {
  if (data.length < 8 || data[0] !== 1 || data[1] !== 1 || data[6] > 88) return null;
  const view = new DataView(data.buffer, data.byteOffset, data.byteLength);
  const rate = view.getUint16(2) * 100;
  if (rate < 8000 || rate > 96000) return null;
  let pred = view.getInt16(4);
  let idx = data[6];
  const n = (data.length - 8) * 2;
  const out = new Int16Array(n);
  for (let i = 0; i < n; i++) {
    let code = data[8 + (i >> 1)];
    if (i & 1) code >>= 4;
    code &= 15;
    const step = STEPS[idx];
    let d = step >> 3;
    if (code & 4) d += step;
    if (code & 2) d += step >> 1;
    if (code & 1) d += step >> 2;
    pred += code & 8 ? -d : d;
    pred = Math.max(-32768, Math.min(32767, pred));
    idx = Math.max(0, Math.min(88, idx + INDEX[code]));
    out[i] = pred;
  }
  return { samples: out, rate };
}

/** How far ahead of the clock of the sound card the blocks are put (a small cushion against the jitter of the network), in seconds. */
const LEAD = 0.12;
/** Past this much queued sound the player jumps to the present: a late sound is worse than a lost one. */
const MAX_QUEUE = 0.6;

/** Plays decoded blocks one after another. Create and start it in a click: the browser lets the sound begin only after one. */
export class AudioPlayer {
  private ctx: AudioContext | null = null;
  private next = 0;

  /** Opens the sound card; false when the browser has none or refuses. */
  start(): boolean {
    if (this.ctx) return true;
    try {
      this.ctx = new AudioContext({ latencyHint: 'interactive' });
      void this.ctx.resume();
      this.next = 0;
      return true;
    } catch {
      this.ctx = null;
      return false;
    }
  }

  /** Queues a block; `samples` are interleaved when there is more than one channel. */
  push(samples: Int16Array, rate: number, channels = 1): void {
    const ctx = this.ctx;
    const frames = Math.floor(samples.length / channels);
    if (!ctx || frames === 0) return;
    const buf = ctx.createBuffer(channels, frames, rate);
    for (let c = 0; c < channels; c++) {
      const ch = buf.getChannelData(c);
      for (let i = 0; i < frames; i++) ch[i] = samples[i * channels + c] / 32768;
    }
    const src = ctx.createBufferSource();
    src.buffer = buf;
    src.connect(ctx.destination);
    const now = ctx.currentTime;
    if (this.next < now + 0.01 || this.next - now > MAX_QUEUE) this.next = now + LEAD;
    src.start(this.next);
    this.next += frames / rate;
  }

  close(): void {
    const ctx = this.ctx;
    this.ctx = null;
    this.next = 0;
    if (ctx) void ctx.close().catch(() => undefined);
  }
}

/**
 * A message of the sound of a remote desktop (the callback of the audio extension of the RDP client): `{type: 'wave', sampleRate, channels,
 * data}` with interleaved 16-bit little endian samples. The volume and the end of the stream are other messages and give null.
 */
export function waveOf(msg: unknown): { samples: Int16Array; rate: number; channels: number } | null {
  if (!msg || typeof msg !== 'object') return null;
  const m = msg as Record<string, unknown>;
  if (m.type !== 'wave') return null;
  const raw = m.data instanceof Uint8Array ? m.data : m.data instanceof ArrayBuffer ? new Uint8Array(m.data) : null;
  const rate = Number(m.sampleRate);
  const channels = Number(m.channels);
  if (!raw || !(rate >= 8000 && rate <= 192000) || !Number.isInteger(channels) || channels < 1 || channels > 8) return null;
  const view = new DataView(raw.buffer, raw.byteOffset, raw.byteLength);
  const samples = new Int16Array(raw.byteLength >> 1);
  for (let i = 0; i < samples.length; i++) samples[i] = view.getInt16(i * 2, true);
  return { samples, rate, channels };
}
