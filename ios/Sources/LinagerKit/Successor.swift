import CryptoKit
import Foundation

/// A server may replace its certificate without the person pinning it again: the new certificate carries the signature of
/// the one before it. This is the verifying half of `internal/pki/successor.go` of the server; the format is described
/// there. Keep them alike.
public enum Successor {
    /// 1.3.6.1.4.1.61183.1.1, the content of the object identifier.
    private static let oid: [UInt8] = [0x2B, 0x06, 0x01, 0x04, 0x01, 0x83, 0xDD, 0x7F, 0x01, 0x01]
    private static let context = Array("linager-successor-v1\0".utf8)
    private static let maxSteps = 64

    private struct Step { let cert: [UInt8]; let signature: [UInt8] }
    private struct History { let identity: [UInt8]; let steps: [Step] }

    /// The fingerprint a certificate is known by: of itself, or, for a replacement, of itself without its history.
    public static func identity(of der: Data) -> String {
        let b = [UInt8](der)
        guard let h = history(b) else { return Fingerprint.of(der: der) }
        return Fingerprint.of(der: Data(h.identity))
    }

    /// The fingerprint to pin from now on when the certificate a server shows is the pinned one or the pinned one leads
    /// to it through signatures; nil otherwise.
    public static func accept(leaf der: Data, pinned: String) -> String? {
        let leaf = [UInt8](der)
        guard let h = history(leaf) else { return nil }
        let identity = Fingerprint.of(der: Data(h.identity))
        if identity == pinned { return identity }
        guard let from = h.steps.lastIndex(where: { Fingerprint.of(der: Data($0.cert)) == pinned }), let own = parts(leaf)?.spki else { return nil }
        for i in from..<h.steps.count {
            guard let signer = parts(h.steps[i].cert)?.spki else { return nil }
            var next = own
            if i + 1 < h.steps.count {
                guard let n = parts(h.steps[i + 1].cert)?.spki else { return nil }
                next = n
            }
            guard verify(key: signer, message: context + next, signature: h.steps[i].signature) else { return nil }
        }
        return identity
    }

    /// nil: the certificate cannot be read or its history is damaged.
    private static func history(_ leaf: [UInt8]) -> History? {
        guard let p = parts(leaf) else { return nil }
        guard let ext = p.history else { return History(identity: leaf, steps: []) }
        guard ext.first == 1 else { return nil }
        var at = 1
        func next() -> [UInt8]? {
            guard at + 2 <= ext.count else { return nil }
            let n = Int(ext[at]) << 8 | Int(ext[at + 1])
            guard n > 0, at + 2 + n <= ext.count else { return nil }
            defer { at += 2 + n }
            return Array(ext[(at + 2)..<(at + 2 + n)])
        }
        guard let identity = next(), parts(identity)?.spki == p.spki else { return nil }
        var steps: [Step] = []
        while at < ext.count {
            guard steps.count < maxSteps, let cert = next(), let signature = next() else { return nil }
            steps.append(Step(cert: cert, signature: signature))
        }
        return History(identity: identity, steps: steps)
    }

    private static func verify(key spki: [UInt8], message: [UInt8], signature: [UInt8]) -> Bool {
        // Ed25519: a SubjectPublicKeyInfo of 44 bytes that ends with the key itself
        let ed: [UInt8] = [0x30, 0x2A, 0x30, 0x05, 0x06, 0x03, 0x2B, 0x65, 0x70, 0x03, 0x21, 0x00]
        if spki.count == 44, Array(spki.prefix(12)) == ed {
            guard let key = try? Curve25519.Signing.PublicKey(rawRepresentation: Data(spki.suffix(32))) else { return false }
            return key.isValidSignature(Data(signature), for: Data(message))
        }
        guard let key = try? P256.Signing.PublicKey(derRepresentation: Data(spki)),
              let sig = try? P256.Signing.ECDSASignature(derRepresentation: Data(signature)) else { return false }
        return key.isValidSignature(sig, for: Data(message))
    }

    // MARK: DER

    /// One element at `at`: its tag, where its content starts and ends.
    private static func read(_ b: [UInt8], _ at: Int) -> (tag: UInt8, start: Int, end: Int)? {
        guard at >= 0, at + 2 <= b.count else { return nil }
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
        return (b[at], p, p + len)
    }

    /// The public key of a certificate (the whole SubjectPublicKeyInfo) and the value of the history extension.
    private static func parts(_ b: [UInt8]) -> (spki: [UInt8], history: [UInt8]?)? {
        guard let cert = read(b, 0), cert.tag == 0x30, let tbs = read(b, cert.start), tbs.tag == 0x30 else { return nil }
        var items: [(at: Int, tag: UInt8, start: Int, end: Int)] = []
        var at = tbs.start
        while at < tbs.end, let t = read(b, at) {
            items.append((at, t.tag, t.start, t.end))
            at = t.end
        }
        // [0] version (when there is one), serial, signature, issuer, validity, subject, public key, [3] extensions
        let first = items.first?.tag == 0xA0 ? 1 : 0
        guard items.count > first + 5 else { return nil }
        let key = items[first + 5]
        let spki = Array(b[key.at..<key.end])
        var found: [UInt8]?
        if let wrapper = items.last(where: { $0.tag == 0xA3 }), let list = read(b, wrapper.start), list.tag == 0x30 {
            var e = list.start
            while e < list.end, let ext = read(b, e) {
                if let name = read(b, ext.start), name.tag == 0x06, Array(b[name.start..<name.end]) == oid {
                    var v = read(b, name.end)
                    if let critical = v, critical.tag == 0x01 { v = read(b, critical.end) }
                    guard let v, v.tag == 0x04 else { return nil }
                    found = Array(b[v.start..<v.end])
                }
                e = ext.end
            }
        }
        return (spki, found)
    }
}
