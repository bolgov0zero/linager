import Foundation

/// What a person wants to see of a certificate: to whom and by whom it was issued, until when it holds, and its fingerprint. Read from the DER of
/// the certificate (the system has no call for it on the phone).
public struct CertInfo: Equatable, Sendable {
    public let subject: String
    public let issuer: String
    public let notAfter: Date?
    /// `SHA256:` and the base64 of the hash (the way the server writes it).
    public let pin: String

    /// A certificate that signed itself.
    public var selfSigned: Bool { subject == issuer }

    public init?(der: Data) {
        let b = [UInt8](der)
        guard let cert = Self.read(b, at: 0), cert.tag == 0x30, let tbs = Self.read(b, at: cert.start), tbs.tag == 0x30 else { return nil }
        var at = tbs.start
        var items: [(tag: UInt8, start: Int, end: Int)] = []
        while at < tbs.end, let t = Self.read(b, at: at) {
            items.append(t)
            at = t.end
        }
        // [0] version (when there is one), serial, signature, issuer, validity, subject
        var i = 0
        if items.first?.tag == 0xA0 { i = 1 }
        guard items.count >= i + 5 else { return nil }
        let issuer = items[i + 2], validity = items[i + 3], subject = items[i + 4]
        self.issuer = Self.name(b, issuer)
        self.subject = Self.name(b, subject)
        var times: [Date] = []
        var t = validity.start
        while t < validity.end, let v = Self.read(b, at: t) {
            if let d = Self.time(b, v) { times.append(d) }
            t = v.end
        }
        notAfter = times.count >= 2 ? times[1] : nil
        pin = CertPin.pin(of: der)
    }

    // MARK: DER

    /// One element at `at`: its tag, where its content starts and ends.
    private static func read(_ b: [UInt8], at: Int) -> (tag: UInt8, start: Int, end: Int)? {
        guard at + 2 <= b.count else { return nil }
        let tag = b[at]
        var len = Int(b[at + 1])
        var p = at + 2
        if len & 0x80 != 0 {
            let n = len & 0x7F
            guard n > 0, n <= 4, p + n <= b.count else { return nil }
            len = 0
            for k in 0..<n { len = len << 8 | Int(b[p + k]) }
            p += n
        }
        guard p + len <= b.count else { return nil }
        return (tag, p, p + len)
    }

    private static func name(_ b: [UInt8], _ seq: (tag: UInt8, start: Int, end: Int)) -> String {
        var common: String?, org: String?, first: String?
        var s = seq.start
        while s < seq.end, let set = read(b, at: s) {
            var a = set.start
            while a < set.end, let pair = read(b, at: a), pair.tag == 0x30 {
                if let oid = read(b, at: pair.start), oid.tag == 0x06, let val = read(b, at: oid.end) {
                    let id = Array(b[oid.start..<oid.end])
                    let text = string(b, val)
                    if first == nil { first = text }
                    if id == [0x55, 0x04, 0x03] { common = text } else if id == [0x55, 0x04, 0x0A] { org = text }
                }
                a = pair.end
            }
            s = set.end
        }
        return common ?? org ?? first ?? ""
    }

    private static func string(_ b: [UInt8], _ v: (tag: UInt8, start: Int, end: Int)) -> String {
        let bytes = Array(b[v.start..<v.end])
        if v.tag == 0x1E {
            return String(decoding: stride(from: 0, to: bytes.count - 1, by: 2).map { UInt16(bytes[$0]) << 8 | UInt16(bytes[$0 + 1]) }, as: UTF16.self)
        }
        return String(decoding: bytes, as: UTF8.self)
    }

    private static func time(_ b: [UInt8], _ v: (tag: UInt8, start: Int, end: Int)) -> Date? {
        guard v.tag == 0x17 || v.tag == 0x18 else { return nil }
        let s = String(decoding: b[v.start..<v.end], as: UTF8.self)
        let digits = s.prefix { $0.isNumber }
        var d = String(digits)
        if v.tag == 0x17 {
            guard d.count >= 10 else { return nil }
            let yy = Int(d.prefix(2)) ?? 0
            d = (yy >= 50 ? "19" : "20") + d
        }
        guard d.count >= 12 else { return nil }
        if d.count == 12 { d += "00" }
        var c = DateComponents()
        c.timeZone = TimeZone(identifier: "UTC")
        c.year = Int(d.prefix(4)); c.month = Int(d.dropFirst(4).prefix(2)); c.day = Int(d.dropFirst(6).prefix(2))
        c.hour = Int(d.dropFirst(8).prefix(2)); c.minute = Int(d.dropFirst(10).prefix(2)); c.second = Int(d.dropFirst(12).prefix(2))
        var cal = Calendar(identifier: .gregorian)
        cal.timeZone = TimeZone(identifier: "UTC")!
        return cal.date(from: c)
    }
}
