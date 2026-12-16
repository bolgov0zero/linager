/**
 * The VP9 stream of the Assistant: whether this application can show it, and the decoder that draws it on the canvas. The web view
 * of the system does the decoding (WebCodecs).
 */

/** The codec string of WebCodecs: the level follows the size of the picture (above 2048×1088 it needs the next one). */
export const vp9Codec = (w: number, h: number): string => (w * h > 2228224 ? 'vp09.00.51.08' : 'vp09.00.40.08');

/** Set when the web view turned out not to decode VP9: tiles are asked for from then on. */
let broken = false;

export function canDecodeVp9(): boolean {
  return !broken && typeof VideoDecoder !== 'undefined' && typeof EncodedVideoChunk !== 'undefined';
}

export function giveUpVp9(): void {
  broken = true;
}

// asked once, so the first connection already knows the answer where the web view has the class and not the codec
if (typeof VideoDecoder !== 'undefined') {
  void VideoDecoder.isConfigSupported({ codec: vp9Codec(1920, 1080) })
    .then((r) => {
      if (!r.supported) giveUpVp9();
    })
    .catch(giveUpVp9);
}

/** One decoder of one connection. Frames are drawn as they come out, in order. */
export class Vp9Stream {
  private decoder: VideoDecoder | null = null;
  private size = '';
  private needKey = true;
  private time = 0;
  /** How many key frames were asked for and have not come. */
  private asked = false;

  constructor(
    private readonly draw: (frame: VideoFrame) => void,
    /** Asks the computer for a whole picture. */
    private readonly wantKey: () => void,
    /** The web view cannot decode VP9 after all. */
    private readonly fail: () => void,
  ) {}

  decode(w: number, h: number, key: boolean, data: Uint8Array): void {
    if (!canDecodeVp9()) return this.fail();
    if (this.size !== `${w}x${h}` || !this.decoder || this.decoder.state !== 'configured') {
      if (!key) return this.ask();
      this.open(w, h);
    }
    if (this.needKey && !key) return this.ask();
    this.needKey = false;
    this.asked = false;
    try {
      this.decoder?.decode(new EncodedVideoChunk({ type: key ? 'key' : 'delta', timestamp: (this.time += 1000), data: data as BufferSource }));
    } catch {
      this.lost();
    }
  }

  /** Waits until the decoder has taken what it was given, so that the pictures are confirmed only as fast as they are shown. */
  async settle(): Promise<void> {
    for (let i = 0; this.decoder && this.decoder.state === 'configured' && this.decoder.decodeQueueSize > 2 && i < 20; i++) {
      await new Promise((done) => setTimeout(done, 10));
    }
  }

  close(): void {
    const d = this.decoder;
    this.decoder = null;
    this.size = '';
    this.needKey = true;
    if (d && d.state !== 'closed') d.close();
  }

  private open(w: number, h: number): void {
    this.close();
    let first = true;
    const decoder: VideoDecoder = new VideoDecoder({
      output: (frame) => {
        first = false;
        if (decoder === this.decoder) this.draw(frame);
        frame.close();
      },
      error: () => {
        if (decoder !== this.decoder) return;
        // an error before the first picture: it is the codec, not a damaged frame
        if (first) {
          giveUpVp9();
          this.fail();
        } else this.lost();
      },
    });
    this.decoder = decoder;
    this.size = `${w}x${h}`;
    try {
      decoder.configure({ codec: vp9Codec(w, h), codedWidth: w, codedHeight: h, optimizeForLatency: true });
    } catch {
      giveUpVp9();
      this.fail();
    }
  }

  private lost(): void {
    this.close();
    this.asked = false;
    this.ask();
  }

  private ask(): void {
    this.needKey = true;
    if (this.asked) return;
    this.asked = true;
    this.wantKey();
  }
}
