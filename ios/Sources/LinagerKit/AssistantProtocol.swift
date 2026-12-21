import Foundation

// The wire format of the Assistant (internal/assist/frames.go, app/frontend/src/lib/assistant/protocol.ts). On the WebSocket one message is
// one frame: the type byte and the payload. Frames up to 15 go from the computer to the phone, from 16 on the other way.

public enum AssistFrameType {
    public static let hello: UInt8 = 1
    public static let tiles: UInt8 = 2
    public static let stats: UInt8 = 3
    public static let end: UInt8 = 4
    public static let clip: UInt8 = 5
    public static let waking: UInt8 = 6
    public static let typed: UInt8 = 7
    /// Who else has the session open, and whether the keyboard and the mouse of the computer are blocked.
    public static let peers: UInt8 = 8
    /// A computer of Quick Support asks its person to allow the connection, or was answered.
    public static let consent: UInt8 = 9
    public static let video: UInt8 = 12
    public static let mark: UInt8 = 13
    public static let cursor: UInt8 = 14
    /// A block of the sound of the computer (AssistAudio); an empty one says there is none to take.
    public static let audio: UInt8 = 15
    public static let input: UInt8 = 16
    public static let clipSet: UInt8 = 18
    public static let clipGet: UInt8 = 19
    public static let monitor: UInt8 = 20
    public static let pause: UInt8 = 21
    public static let type: UInt8 = 22
    public static let ack: UInt8 = 25
    /// Block or free the keyboard and the mouse of the computer itself.
    public static let lock: UInt8 = 26
    /// Send the sound of the computer, or stop.
    public static let audioCtl: UInt8 = 27
}

/// A monitor of the computer; the list has the primary one first.
public struct AssistMonitor: Decodable, Hashable, Sendable {
    public let x: Int
    public let y: Int
    public let w: Int
    public let h: Int
    public let primary: Bool

    public init(x: Int, y: Int, w: Int, h: Int, primary: Bool) {
        self.x = x
        self.y = y
        self.w = w
        self.h = h
        self.primary = primary
    }

    enum CodingKeys: String, CodingKey { case x, y, w, h, primary }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        x = try c.decodeIfPresent(Int.self, forKey: .x) ?? 0
        y = try c.decodeIfPresent(Int.self, forKey: .y) ?? 0
        w = try c.decode(Int.self, forKey: .w)
        h = try c.decode(Int.self, forKey: .h)
        primary = try c.decodeIfPresent(Bool.self, forKey: .primary) ?? false
    }
}

/// The size of the picture, sent first and after every change of it.
public struct AssistHello: Decodable, Hashable, Sendable {
    public let w: Int
    public let h: Int
    public let user: String
    public let monitors: [AssistMonitor]
    /// The index of the monitor shown, -1 for all of them as one picture.
    public let monitor: Int
    /// "linux" or "mac", empty for Windows.
    public let platform: String
    /// The screen can only be watched: a Mac without the Accessibility permission.
    public let noInput: Bool
    /// The computer can send VP9.
    public let vp9: Bool
    /// The keyboard and the mouse of the computer itself can be blocked, and its sound can be sent.
    public let lock: Bool
    public let audio: Bool

    public init(w: Int, h: Int, user: String = "", monitors: [AssistMonitor] = [], monitor: Int = -1, platform: String = "", noInput: Bool = false, vp9: Bool = false, lock: Bool = false, audio: Bool = false) {
        self.vp9 = vp9
        self.lock = lock
        self.audio = audio
        self.w = w
        self.h = h
        self.user = user
        self.monitors = monitors
        self.monitor = monitor
        self.platform = platform
        self.noInput = noInput
    }

    enum CodingKeys: String, CodingKey {
        case w, h, user, monitors, monitor, platform, vp9, lock, audio
        case noInput = "no_input"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        w = try c.decode(Int.self, forKey: .w)
        h = try c.decode(Int.self, forKey: .h)
        user = try c.decodeIfPresent(String.self, forKey: .user) ?? ""
        // a monitor that is not a rectangle is dropped
        monitors = ((try? c.decodeIfPresent([AssistMonitor].self, forKey: .monitors)) ?? nil)?.filter { $0.w > 0 && $0.h > 0 } ?? []
        monitor = try c.decodeIfPresent(Int.self, forKey: .monitor) ?? -1
        platform = try c.decodeIfPresent(String.self, forKey: .platform) ?? ""
        noInput = try c.decodeIfPresent(Bool.self, forKey: .noInput) ?? false
        vp9 = try c.decodeIfPresent(Bool.self, forKey: .vp9) ?? false
        lock = try c.decodeIfPresent(Bool.self, forKey: .lock) ?? false
        audio = try c.decodeIfPresent(Bool.self, forKey: .audio) ?? false
    }

    public var isLinux: Bool { platform == "linux" }
    public var isMac: Bool { platform == "mac" }
}

public struct AssistStats: Decodable, Hashable, Sendable {
    public let fps: Double
    public let kbps: Int
    public let q: Int
    /// "default" normally, "winlogon" on the lock, sign-in or UAC screen, "screen-saver" with a screen saver.
    public let desktop: String
    /// "vp9" or "tiles": how the picture comes now.
    public let codec: String

    public init(fps: Double = 0, kbps: Int = 0, q: Int = 0, desktop: String = "default", codec: String = "tiles") {
        self.codec = codec
        self.fps = fps
        self.kbps = kbps
        self.q = q
        self.desktop = desktop
    }

    enum CodingKeys: String, CodingKey { case fps, kbps, q, desktop, codec }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        fps = try c.decodeIfPresent(Double.self, forKey: .fps) ?? 0
        kbps = try c.decodeIfPresent(Int.self, forKey: .kbps) ?? 0
        q = try c.decodeIfPresent(Int.self, forKey: .q) ?? 0
        desktop = try c.decodeIfPresent(String.self, forKey: .desktop) ?? "default"
        codec = try c.decodeIfPresent(String.self, forKey: .codec) ?? "tiles"
    }

    /// The screen of a sign-in or of a UAC prompt: the only one a login or a password can be typed on.
    public var isSignInDesktop: Bool { desktop == "winlogon" }
}

public struct AssistTile: Hashable, Sendable {
    public let x: Int
    public let y: Int
    public let w: Int
    public let h: Int
    public let jpeg: Data

    public init(x: Int, y: Int, w: Int, h: Int, jpeg: Data) {
        self.x = x
        self.y = y
        self.w = w
        self.h = h
        self.jpeg = jpeg
    }
}

/// What the computer says.
/// One frame of the VP9 stream.
public struct AssistVideo: Hashable, Sendable {
    public let w: Int
    public let h: Int
    public let key: Bool
    public let data: Data

    public init(w: Int, h: Int, key: Bool, data: Data) {
        self.w = w
        self.h = h
        self.key = key
        self.data = data
    }

    /// The payload of a video message: flags (bit 0: a key frame), width and height (16 bits each), the frame.
    public init?(payload: Data) {
        let b = [UInt8](payload.prefix(5))
        guard payload.count > 5 else { return nil }
        w = Int(b[1]) << 8 | Int(b[2])
        h = Int(b[3]) << 8 | Int(b[4])
        key = b[0] & 1 != 0
        data = Data(payload.dropFirst(5))
        guard w > 0, h > 0 else { return nil }
    }
}

/// The shape of the pointer of the computer: a picture with its hot spot, or the ordinary arrow of the phone.
public struct AssistCursor: Decodable, Hashable, Sendable {
    public let isDefault: Bool
    public let w: Int
    public let h: Int
    public let x: Int
    public let y: Int
    public let png: Data

    enum CodingKeys: String, CodingKey {
        case isDefault = "default", w, h, x, y, png
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        w = max(0, min(128, try c.decodeIfPresent(Int.self, forKey: .w) ?? 0))
        h = max(0, min(128, try c.decodeIfPresent(Int.self, forKey: .h) ?? 0))
        x = max(0, min(max(0, w - 1), try c.decodeIfPresent(Int.self, forKey: .x) ?? 0))
        y = max(0, min(max(0, h - 1), try c.decodeIfPresent(Int.self, forKey: .y) ?? 0))
        png = try c.decodeIfPresent(Data.self, forKey: .png) ?? Data()
        let plain = try c.decodeIfPresent(Bool.self, forKey: .isDefault) ?? false
        isDefault = plain || w == 0 || h == 0 || png.isEmpty || png.count > 150_000
    }
}

public enum AssistantEvent: Sendable, Equatable {
    case cursor(AssistCursor)
    case video(AssistVideo)
    /// The number of the picture just sent: answered once it is shown.
    case mark(UInt32)
    case hello(AssistHello)
    case tiles([AssistTile])
    case stats(AssistStats)
    /// The helper stops; `reconnect` asks to connect again (the screen changed: the desktop opened after the sign-in, the screen was locked).
    case end(reason: String, reconnect: Bool)
    /// The text of the clipboard of the computer, the answer to `clipGet`.
    case clip(String)
    /// The screen of the computer is off and is being woken (`true`), or it is awake again.
    case waking(Bool)
    case consent(waiting: Bool)
    /// Who has blocked the keyboard and the mouse of the computer (the name, empty when it is not given); nil when they are free.
    case peers(lockedBy: String?)
    /// A block of the sound of the computer, as it came (see `AssistAudio.unpack`); empty: the computer has no sound to take.
    case audio(Data)
    /// The answer to a typing: it was typed, or why it was not ("desktop": the screen is not a sign-in or a UAC prompt now; "unsupported"; "failed").
    case typed(ok: Bool, reason: String?)
    /// The connection is closed. `code` is 4031 when the session is already open in another Assistant.
    case closed(reason: String, code: Int)
}

public enum AssistProtocol {
    /// The tiles of a Tiles payload: u16 count, then x, y, w, h (u16) and the length (u32, big endian) with the JPEG bytes. Nil when the payload is
    /// cut or lies about a length.
    public static func parseTiles(_ data: Data) -> [AssistTile]? {
        let b = [UInt8](data)
        guard b.count >= 2 else { return nil }
        let count = Int(b[0]) << 8 | Int(b[1])
        var tiles: [AssistTile] = []
        tiles.reserveCapacity(count)
        var at = 2
        for _ in 0..<count {
            guard at + 12 <= b.count else { return nil }
            func u16(_ o: Int) -> Int { Int(b[o]) << 8 | Int(b[o + 1]) }
            let len = Int(b[at + 8]) << 24 | Int(b[at + 9]) << 16 | Int(b[at + 10]) << 8 | Int(b[at + 11])
            let start = at + 12
            guard len >= 0, len <= b.count - start else { return nil }
            tiles.append(AssistTile(x: u16(at), y: u16(at + 2), w: u16(at + 4), h: u16(at + 6), jpeg: Data(b[start..<start + len])))
            at = start + len
        }
        return tiles
    }

    /// A frame the computer sent, as an event; nil for a frame that is not understood (it is skipped).
    public static func event(from message: Data) -> AssistantEvent? {
        guard let type = message.first else { return nil }
        let body = message.dropFirst()
        let dec = JSONDecoder()
        switch type {
        case AssistFrameType.hello: return (try? dec.decode(AssistHello.self, from: body)).map { .hello($0) }
        case AssistFrameType.tiles: return parseTiles(Data(body)).map { .tiles($0) }
        case AssistFrameType.video: return AssistVideo(payload: Data(body)).map { .video($0) }
        case AssistFrameType.cursor: return (try? dec.decode(AssistCursor.self, from: body)).map { .cursor($0) }
        case AssistFrameType.mark:
            struct M: Decodable { let seq: UInt32 }
            return (try? dec.decode(M.self, from: body)).map { .mark($0.seq) }
        case AssistFrameType.stats: return (try? dec.decode(AssistStats.self, from: body)).map { .stats($0) }
        case AssistFrameType.end:
            struct E: Decodable { let reason: String?; let reconnect: Bool? }
            guard let e = try? dec.decode(E.self, from: body) else { return nil }
            return .end(reason: e.reason ?? "", reconnect: e.reconnect ?? false)
        case AssistFrameType.clip:
            struct C: Decodable { let text: String? }
            return (try? dec.decode(C.self, from: body)).map { .clip($0.text ?? "") }
        case AssistFrameType.consent:
            struct Q: Decodable { let state: String? }
            return (try? dec.decode(Q.self, from: body)).map { .consent(waiting: $0.state == "waiting") }
        case AssistFrameType.audio: return .audio(Data(body))
        case AssistFrameType.peers:
            struct P: Decodable { let locked: Bool?; let lockedBy: String?; enum CodingKeys: String, CodingKey { case locked, lockedBy = "locked_by" } }
            guard let p = try? dec.decode(P.self, from: body) else { return nil }
            let by = String((p.lockedBy ?? "").unicodeScalars.map { $0.value < 0x20 || $0.value == 0x7f ? " " : Character($0) }.prefix(80))
            return .peers(lockedBy: p.locked == true ? by.trimmingCharacters(in: .whitespaces) : nil)
        case AssistFrameType.waking:
            struct W: Decodable { let on: Bool? }
            return (try? dec.decode(W.self, from: body)).map { .waking($0.on ?? false) }
        case AssistFrameType.typed:
            struct T: Decodable { let ok: Bool?; let reason: String? }
            return (try? dec.decode(T.self, from: body)).map { .typed(ok: $0.ok ?? false, reason: $0.reason) }
        default: return nil
        }
    }
}

/// An input event to the computer (the pixels are those of the picture).
public enum AssistInput: Sendable, Equatable {
    case move(x: Int, y: Int)
    /// A mouse button: 0 left, 1 middle, 2 right, 3 back, 4 forward.
    case button(Int, down: Bool, x: Int, y: Int)
    /// The wheel in notches; positive is down and right.
    case wheel(dx: Int, dy: Int)
    /// A key by its scan code (PC set 1); `ext` for the extended (E0) keys.
    case key(sc: Int, ext: Bool, down: Bool)
    /// Ctrl+Alt+Del.
    case ctrlAltDel
    /// A character by its Unicode value (the remote desktop carries it natively; the Assistant has no such frame and ignores it).
    case unicode(scalar: UInt32, down: Bool)

    /// The frame: the type byte, then JSON.
    public var frame: Data {
        var d: [String: Any]
        switch self {
        case .move(let x, let y): d = ["t": "m", "x": clamp(x), "y": clamp(y)]
        case .button(let b, let down, let x, let y): d = ["t": "b", "b": b, "d": down, "x": clamp(x), "y": clamp(y)]
        case .wheel(let dx, let dy): d = ["t": "w", "dx": max(-50, min(50, dx)), "dy": max(-50, min(50, dy))]
        case .key(let sc, let ext, let down): d = ["t": "k", "sc": sc, "ext": ext, "d": down]
        case .ctrlAltDel: d = ["t": "cad"]
        case .unicode: return Data()
        }
        return Self.build(AssistFrameType.input, d)
    }

    private func clamp(_ v: Int) -> Int { max(0, min(65535, v)) }

    static func build(_ type: UInt8, _ json: [String: Any]) -> Data {
        var out = Data([type])
        out.append((try? JSONSerialization.data(withJSONObject: json, options: [.sortedKeys])) ?? Data("{}".utf8))
        return out
    }
}

/// The frames the phone sends besides the input.
public enum AssistCommand {
    public static let clipMax = 1 << 20
    public static let typingMax = 512

    public static func clipSet(_ text: String) -> Data? {
        guard text.utf8.count <= clipMax else { return nil }
        return AssistInput.build(AssistFrameType.clipSet, ["text": text])
    }

    public static var clipGet: Data { Data([AssistFrameType.clipGet]) }

    /// Blocks (`on`) or frees the keyboard and the mouse of the computer itself; the state comes back to everyone in the session as `.peers`.
    public static func lock(_ on: Bool) -> Data { AssistInput.build(AssistFrameType.lock, ["on": on]) }

    /// Starts or stops the sound of the computer. It is off until it is asked for.
    public static func audio(_ on: Bool) -> Data { AssistInput.build(AssistFrameType.audioCtl, ["on": on]) }

    /// Shows this monitor: its index, or -1 for all of them as one picture.
    /// The pictures up to `seq` are shown; `key` asks for a whole one (the decoder lost its place).
    public static func ack(_ seq: UInt32, key: Bool = false) -> Data {
        AssistInput.build(AssistFrameType.ack, key ? ["seq": seq, "key": true] : ["seq": seq])
    }

    public static func monitor(_ index: Int) -> Data { AssistInput.build(AssistFrameType.monitor, ["i": index]) }

    /// Stops the pictures (the screen is hidden) or lets them go on.
    public static func pause(_ on: Bool) -> Data { AssistInput.build(AssistFrameType.pause, ["on": on]) }

    /// A text to type on the sign-in or the UAC screen, then Tab or Enter or nothing. Nil when the text is empty, too long or has control characters.
    public static func typing(_ text: String, after: String = "", label: String = "") -> Data? {
        guard !text.isEmpty, text.count <= typingMax, !text.unicodeScalars.contains(where: { $0.value < 0x20 || $0.value == 0x7f }) else { return nil }
        var json: [String: Any] = ["text": text]
        if !after.isEmpty { json["after"] = after }
        let cleanLabel = String(label.unicodeScalars.map { $0.value < 0x20 || $0.value == 0x7f ? " " : Character($0) }.prefix(80))
        if !cleanLabel.isEmpty { json["label"] = cleanLabel }
        return AssistInput.build(AssistFrameType.type, json)
    }
}

/// The picture settings of a computer (kept on the server, one set per computer, shared with the desktop application).
/// The picture settings of the Assistant: one set for every computer and every client of the account.
public struct AssistSettings: Codable, Hashable, Sendable {
    public var colors: String
    public var fps: Int
    public var mbit: Double
    public var nolimit: Bool
    public var auto: Bool
    public var showCursor: Bool?
    /// "tiles" or "vp9"; a server of an earlier version says nothing.
    public var codec: String?
    /// "off": the wallpaper and the effects of a Windows computer are switched off while it is looked at.
    public var effects: String?

    public init(colors: String = "24", fps: Int = 15, mbit: Double = 4, nolimit: Bool = false, auto: Bool = true, showCursor: Bool? = false, codec: String? = nil, effects: String? = nil) {
        self.effects = effects
        self.colors = colors
        self.fps = fps
        self.mbit = mbit
        self.nolimit = nolimit
        self.auto = auto
        self.showCursor = showCursor
        self.codec = codec
    }

    enum CodingKeys: String, CodingKey {
        case colors, fps, mbit, nolimit, auto, codec, effects
        case showCursor = "show_cursor"
    }

    /// The three ready qualities: performance, standard, quality.
    public enum Preset: String, CaseIterable, Sendable {
        case eco, normal, hq

        public var colors: String { self == .eco ? "256" : "24" }
        public var fps: Int {
            switch self {
            case .eco: 8
            case .normal: 15
            case .hq: 30
            }
        }
        public var mbit: Double {
            switch self {
            case .eco: 1
            case .normal: 4
            case .hq: 12
            }
        }
    }

    /// The values of the fine settings; "no limit" of the traffic is one more beside the last.
    public static let fpsSteps = [5, 8, 15, 20, 30]
    public static let mbitSteps: [Double] = [0.5, 1, 2, 4, 8, 12]
    public static let colorModes = ["24", "16", "256", "gray"]

    /// These settings with a ready quality: the colours, the frame rate and the limit; the rest stays.
    public func with(_ p: Preset) -> AssistSettings {
        var s = self
        s.colors = p.colors
        s.fps = p.fps
        s.mbit = p.mbit
        s.nolimit = false
        return s
    }

    /// The ready quality these settings equal. The pointer and "lower by itself" are not part of one; VP9 has no colour modes.
    public var preset: Preset? {
        Preset.allCases.first { p in
            p.fps == fps && !nolimit && p.mbit == mbit && (codec == "vp9" || p.colors == colors)
        }
    }
}
