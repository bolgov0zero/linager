/// The TLS key exchange the server saw on a connection ("X25519MLKEM768", "X25519"): hybrid post-quantum when ML-KEM is
/// part of it. It is about the encryption of the traffic only, not about how the two sides prove who they are.
public enum KeyExchange {
    public static func isHybrid(_ kex: String) -> Bool { kex.contains("MLKEM") }
    public static func name(_ kex: String) -> String { kex.hasPrefix("Curve") ? String(kex.dropFirst(5)) : kex }
}
