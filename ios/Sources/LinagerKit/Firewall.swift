import Foundation

// The rules of nftables as the pages read and write them. The same as app/frontend/src/lib/fw-rule.ts and fw-view.ts of the
// desktop application: a change there is a change here (the journal tells the rules apart by the id both of them compute).

public enum FwVerdict: String, CaseIterable, Sendable { case accept, drop, reject, other }
public enum FwProto: String, CaseIterable, Sendable { case tcp, udp, icmp, any }

/// The fields of the form of a rule.
public struct FwRuleForm: Equatable, Sendable {
    public var proto: FwProto
    public var port: String
    public var source: String
    public var action: FwVerdict
    public var comment: String

    public init(proto: FwProto = .tcp, port: String = "", source: String = "", action: FwVerdict = .accept, comment: String = "") {
        self.proto = proto
        self.port = port
        self.source = source
        self.action = action
        self.comment = comment
    }
}

/// What is wrong with the form (the key of the text of the application).
public enum FwFormError: String, Error, Sendable { case portProto, portFormat, portRange, source, list, empty }

/// A readable view of a rule.
public struct FwRuleView: Equatable, Sendable {
    public var action: FwVerdict
    /// "TCP", "UDP", "ICMP"... or "" for any.
    public var proto: String
    /// "22" or "80, 443".
    public var port: String
    public var source: String
    public var iface: String
    public var comment: String
    /// What did not fit the other fields.
    public var extra: String
    public var logged: Bool

    /// "TCP 22"; "" when the rule is about everything.
    public var what: String { [proto == "ICMPV6" ? "ICMPv6" : proto, port].filter { !$0.isEmpty }.joined(separator: " ") }
}

public enum FwRules {
    private static let logPattern = #"(?:\blimit\s+rate\s+\S+(?:\s+burst\s+\d+\s+\w+)?\s+)?\blog\s+prefix\s+"lg:[^"]*"(?:\s+level\s+\w+)?"#
    private static let counterPattern = #"\bcounter(?: packets \d+ bytes \d+)?\b"#

    private static func regex(_ pattern: String) -> NSRegularExpression { try! NSRegularExpression(pattern: pattern) } // swiftlint:disable:this force_try

    private static func groups(_ pattern: String, _ text: String) -> [String]? {
        let ns = text as NSString
        guard let m = regex(pattern).firstMatch(in: text, range: NSRange(location: 0, length: ns.length)) else { return nil }
        return (0..<m.numberOfRanges).map { m.range(at: $0).location == NSNotFound ? "" : ns.substring(with: m.range(at: $0)) }
    }

    private static func replaceFirst(_ pattern: String, in text: String, with: String) -> String {
        let ns = text as NSString
        guard let m = regex(pattern).firstMatch(in: text, range: NSRange(location: 0, length: ns.length)) else { return text }
        return ns.replacingCharacters(in: m.range, with: with)
    }

    private static func has(_ pattern: String, _ text: String) -> Bool { groups(pattern, text) != nil }

    /// Blanks collapsed, the way the server writes a rule.
    public static func normalized(_ text: String) -> String {
        text.split(whereSeparator: \.isWhitespace).joined(separator: " ")
    }

    /// The rule that lets the replies of existing connections through: the agent puts it first in every chain, it is not shown.
    public static func isSystem(_ text: String) -> Bool {
        has(#"^ct state (?:\{\s*)?established,\s*related(?:\s*\})?(?: counter(?: packets \d+ bytes \d+)?)? accept$"#, normalized(text))
    }

    private static func list(_ value: String) -> String {
        value.replacingOccurrences(of: "{", with: "").replacingOccurrences(of: "}", with: "")
            .split(separator: ",").map { $0.trimmingCharacters(in: .whitespaces) }.filter { !$0.isEmpty }.joined(separator: ", ")
    }

    public static func parse(_ text: String) -> FwRuleView {
        var t = " \(normalized(text)) "
        func take(_ pattern: String) -> [String]? {
            guard let g = groups(pattern, t) else { return nil }
            t = replaceFirst(pattern, in: t, with: " ")
            return g
        }
        let comment = take(#"\bcomment "([^"]*)""#)?[1] ?? ""
        let logged = take(logPattern) != nil
        _ = take(counterPattern)
        let verdict = take(#"\b(accept|drop|reject)\b"#).flatMap { FwVerdict(rawValue: $0[1]) }

        var proto = ""
        var port = ""
        if let d = take(#"\b(tcp|udp)\s+dport\s+(\{[^}]*\}|\S+)"#) {
            proto = d[1]
            port = list(d[2])
        } else if let l4 = take(#"\bmeta\s+l4proto\s+(\{[^}]*\}|\S+)"#) ?? take(#"\bip6?\s+protocol\s+(\{[^}]*\}|\S+)"#) ?? take(#"\bip6\s+nexthdr\s+(\{[^}]*\}|\S+)"#) {
            proto = list(l4[1])
        }
        let source = take(#"\bip6?\s+saddr\s+(\{[^}]*\}|\S+)"#).map { list($0[1]) } ?? ""
        let iface = take(#"\biif(?:name)?\s+"?([\w.*-]+)"?"#)?[1] ?? ""
        let state = take(#"\bct\s+state\s+(\{[^}]*\}|\S+)"#)
        var extra = t.trimmingCharacters(in: .whitespaces)
        if let state {
            extra = "ct state " + list(state[1]).replacingOccurrences(of: ", ", with: ",") + (extra.isEmpty ? "" : " · " + extra)
        }
        return FwRuleView(action: verdict ?? .other, proto: proto.uppercased(), port: port, source: source, iface: iface, comment: comment, extra: extra, logged: logged)
    }

    /// The rule without the part of the journal.
    public static func stripLog(_ text: String) -> String { normalized(replaceFirst(logPattern, in: text, with: " ")) }

    public static func isLogged(_ text: String) -> Bool { has(logPattern, text) }

    /// Whether the rule has a verdict the journal can show.
    public static func canLog(_ text: String) -> Bool { has(#"\b(accept|drop|reject)\b"#, stripLog(text)) }

    /// A short stable id of a rule (its text without the journal part and the counter): the log prefix carries it.
    public static func logID(_ text: String) -> String {
        let norm = stripLog(text).replacingOccurrences(of: #"\bcounter(?: packets \d+ bytes \d+)?"#, with: "", options: .regularExpression)
            .filter { !$0.isWhitespace }
        var h: UInt32 = 0x811c_9dc5
        for u in norm.utf16 {
            h ^= UInt32(u)
            h = h &* 0x0100_0193
        }
        return String(String(format: "%08x", h).prefix(4))
    }

    /// Adds the part of the journal (before the counter or the verdict) or takes it out.
    public static func setLogged(_ text: String, chain: String, on: Bool) -> String {
        let base = stripLog(text)
        guard on else { return base }
        let ns = base as NSString
        guard let verdict = regex(#"\b(accept|drop|reject)\b"#).firstMatch(in: base, range: NSRange(location: 0, length: ns.length)) else { return base }
        let letter = ["accept": "A", "drop": "D", "reject": "R"][ns.substring(with: verdict.range)] ?? "A"
        let part = "limit rate 5/second log prefix \"lg:\(chain):\(logID(base)):\(letter) \""
        let counter = regex(#"\bcounter\b"#).firstMatch(in: base, range: NSRange(location: 0, length: ns.length))
        let at = counter?.range.location ?? verdict.range.location
        return normalized(ns.substring(to: at) + part + " " + ns.substring(from: at))
    }

    // MARK: address lists (as fw-sets.ts of the desktop)

    /// An IPv4 address or network: 10.0.0.1 or 10.0.0.0/24.
    public static func isIPv4(_ value: String) -> Bool {
        guard let g = groups(#"^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})(?:/(\d{1,2}))?$"#, value) else { return false }
        return g[1...4].allSatisfy { (Int($0) ?? 256) <= 255 } && (g[5].isEmpty || (Int(g[5]) ?? 33) <= 32)
    }

    /// An IPv6 address or network, checked loosely: the agent checks it again with nft.
    public static func isIPv6(_ value: String) -> Bool {
        let parts = value.split(separator: "/", omittingEmptySubsequences: false).map(String.init)
        guard parts.count <= 2, let address = parts.first, address.contains(":"), has(#"^[0-9a-fA-F:]+$"#, address) else { return false }
        if address.components(separatedBy: "::").count > 2 || address.contains(":::") { return false }
        if address.split(separator: ":").contains(where: { $0.count > 4 }) { return false }
        return parts.count == 1 || (has(#"^\d{1,3}$"#, parts[1]) && (Int(parts[1]) ?? 129) <= 128)
    }

    /// Splits pasted text into the addresses of a family (spaces, commas, semicolons or new lines between them) and what is not one.
    public static func addresses(_ text: String, family: String) -> (items: [String], bad: [String]) {
        var items: [String] = []
        var bad: [String] = []
        for raw in text.split(whereSeparator: { $0.isWhitespace || $0 == "," || $0 == ";" }).map(String.init) {
            if family == "ipv6" ? isIPv6(raw) : isIPv4(raw) {
                if !items.contains(raw) { items.append(raw) }
            } else {
                bad.append(raw)
            }
        }
        return (items, bad)
    }

    /// The name a list may have.
    public static func isListName(_ name: String) -> Bool { has(#"^[a-z][a-z0-9_]{0,30}$"#, name) }

    /// How many rules refer to the list `@name`.
    public static func uses(of name: String, in rules: [String]) -> Int {
        rules.filter { has("@\(NSRegularExpression.escapedPattern(for: name))(?![a-z0-9_])", $0) }.count
    }

    /// The text of a rule from the form. `lists`: the names of the address lists and whether each holds IPv6.
    public static func build(_ form: FwRuleForm, lists: [FwSet] = []) -> Result<String, FwFormError> {
        let port = form.port.filter { !$0.isWhitespace }
        let source = form.source.trimmingCharacters(in: .whitespaces)
        let comment = form.comment.trimmingCharacters(in: .whitespaces).replacingOccurrences(of: "\"", with: "")
        if (form.proto == .icmp || form.proto == .any) && !port.isEmpty { return .failure(.portProto) }
        if !port.isEmpty && !has(#"^\d{1,5}(,\d{1,5})*$"#, port) { return .failure(.portFormat) }
        let ports = port.isEmpty ? [] : port.split(separator: ",").map(String.init)
        if ports.contains(where: { (Int($0) ?? 0) < 1 || (Int($0) ?? 0) > 65535 }) { return .failure(.portRange) }
        var saddr = ""
        if source.hasPrefix("@") {
            if !has(#"^@[a-z][a-z0-9_]{0,30}$"#, source) { return .failure(.source) }
            guard let l = lists.first(where: { $0.name == String(source.dropFirst()) }) else { return .failure(.list) }
            saddr = "\(l.family == "ipv6" ? "ip6" : "ip") saddr \(source)"
        } else if !source.isEmpty {
            if !has(#"^[0-9a-fA-F:.]+(/\d{1,3})?$"#, source) { return .failure(.source) }
            saddr = "\(source.contains(":") ? "ip6" : "ip") saddr \(source)"
        }
        if form.proto == .any && source.isEmpty && comment.isEmpty { return .failure(.empty) }
        var parts: [String] = []
        if !saddr.isEmpty { parts.append(saddr) }
        switch form.proto {
        case .tcp, .udp:
            if ports.isEmpty { parts.append("meta l4proto \(form.proto.rawValue)") } else {
                parts.append("\(form.proto.rawValue) dport \(ports.count > 1 ? "{ \(ports.joined(separator: ", ")) }" : ports[0])")
            }
        case .icmp: parts.append("ip protocol icmp")
        case .any: break
        }
        parts.append("counter \(form.action.rawValue)")
        if !comment.isEmpty { parts.append("comment \"\(comment)\"") }
        return .success(parts.joined(separator: " "))
    }

    /// The fields that give exactly this rule, or nil when it says more than the form can: it is then edited as a line of nft.
    public static func form(of text: String, lists: [FwSet] = []) -> FwRuleForm? {
        let v = parse(stripLog(text))
        let proto: FwProto? = switch v.proto {
        case "TCP": .tcp
        case "UDP": .udp
        case "ICMP": .icmp
        case "": .any
        default: nil
        }
        guard v.action != .other, let proto, v.extra.isEmpty, v.iface.isEmpty, !v.source.contains(",") else { return nil }
        let form = FwRuleForm(proto: proto, port: v.port.filter { !$0.isWhitespace }, source: v.source, action: v.action, comment: v.comment)
        func plain(_ rule: String) -> String {
            normalized(stripLog(rule).replacingOccurrences(of: #"\bcounter(?: packets \d+ bytes \d+)?"#, with: " ", options: .regularExpression))
        }
        guard case .success(let built) = build(form, lists: lists), plain(built) == plain(text) else { return nil }
        return form
    }
}
