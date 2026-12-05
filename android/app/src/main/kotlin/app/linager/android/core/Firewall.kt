package app.linager.android.core

// The rules of nftables as a form and as a line (ios/Sources/LinagerKit/Firewall.swift). A change there is a change here.

enum class FwVerdict { ACCEPT, DROP, REJECT, OTHER; val word get() = name.lowercase() }
enum class FwProto { TCP, UDP, ICMP, ANY }

data class FwRuleForm(val proto: FwProto = FwProto.TCP, val port: String = "", val source: String = "", val action: FwVerdict = FwVerdict.ACCEPT, val comment: String = "")

data class FwRuleView(val action: FwVerdict, val proto: String, val port: String, val source: String, val iface: String, val comment: String, val extra: String, val logged: Boolean) {
    val what get() = listOf(if (proto == "ICMPV6") "ICMPv6" else proto, port).filter { it.isNotEmpty() }.joinToString(" ")
}

/** `error` is the key `srv.fw.err.<error>` of the strings. */
data class FwBuilt(val text: String? = null, val error: String? = null)

object FwRules {
    private val logPattern = Regex("""(?:\blimit\s+rate\s+\S+(?:\s+burst\s+\d+\s+\w+)?\s+)?\blog\s+prefix\s+"lg:[^"]*"(?:\s+level\s+\w+)?""")
    private val counter = Regex("""\bcounter(?: packets \d+ bytes \d+)?\b""")
    private val verdictWord = Regex("""\b(accept|drop|reject)\b""")

    fun normalized(text: String) = text.split(Regex("\\s+")).filter { it.isNotEmpty() }.joinToString(" ")

    /** The rule of the answers to what the server asked itself: the system keeps it, the person does not see it. */
    fun isSystem(text: String) = Regex("""^ct state (?:\{\s*)?established,\s*related(?:\s*\})?(?: counter(?: packets \d+ bytes \d+)?)? accept$""").matches(normalized(text))

    private fun list(value: String) = value.replace("{", "").replace("}", "").split(',').map { it.trim() }.filter { it.isNotEmpty() }.joinToString(", ")

    fun parse(text: String): FwRuleView {
        var t = " ${normalized(text)} "
        fun take(pattern: Regex): List<String>? {
            val m = pattern.find(t) ?: return null
            t = t.replaceRange(m.range, " ")
            return m.groupValues
        }
        fun take(pattern: String) = take(Regex(pattern))
        val comment = take("""\bcomment "([^"]*)"""")?.get(1).orEmpty()
        val logged = take(logPattern) != null
        take(counter)
        val verdict = take(verdictWord)?.get(1)?.let { w -> FwVerdict.entries.first { it.word == w } }
        var proto = ""
        var port = ""
        val d = take("""\b(tcp|udp)\s+dport\s+(\{[^}]*\}|\S+)""")
        if (d != null) {
            proto = d[1]
            port = list(d[2])
        } else {
            val l4 = take("""\bmeta\s+l4proto\s+(\{[^}]*\}|\S+)""") ?: take("""\bip6?\s+protocol\s+(\{[^}]*\}|\S+)""") ?: take("""\bip6\s+nexthdr\s+(\{[^}]*\}|\S+)""")
            if (l4 != null) proto = list(l4[1])
        }
        val source = take("""\bip6?\s+saddr\s+(\{[^}]*\}|\S+)""")?.let { list(it[1]) }.orEmpty()
        val iface = take("""\biif(?:name)?\s+"?([\w.*-]+)"?""")?.get(1).orEmpty()
        val state = take("""\bct\s+state\s+(\{[^}]*\}|\S+)""")
        var extra = t.trim()
        if (state != null) extra = "ct state " + list(state[1]).replace(", ", ",") + if (extra.isEmpty()) "" else " · $extra"
        return FwRuleView(verdict ?: FwVerdict.OTHER, proto.uppercase(), port, source, iface, comment, extra, logged)
    }

    fun stripLog(text: String) = normalized(logPattern.replaceFirst(normalized(text), " "))
    fun isLogged(text: String) = logPattern.containsMatchIn(text)
    fun canLog(text: String) = verdictWord.containsMatchIn(stripLog(text))

    fun logId(text: String): String {
        val norm = stripLog(text).replace(Regex("""\bcounter(?: packets \d+ bytes \d+)?"""), "").filterNot { it.isWhitespace() }
        var h = 0x811c9dc5.toInt()
        for (c in norm) {
            h = h xor c.code
            h *= 0x01000193
        }
        return String.format("%08x", h).take(4)
    }

    fun setLogged(text: String, chain: String, on: Boolean): String {
        val base = stripLog(text)
        if (!on) return base
        val verdict = verdictWord.find(base) ?: return base
        val letter = mapOf("accept" to "A", "drop" to "D", "reject" to "R")[verdict.value] ?: "A"
        val part = "limit rate 5/second log prefix \"lg:$chain:${logId(base)}:$letter \""
        val at = Regex("""\bcounter\b""").find(base)?.range?.first ?: verdict.range.first
        return normalized(base.substring(0, at) + part + " " + base.substring(at))
    }

    fun isIpv4(value: String): Boolean {
        val m = Regex("""^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})(?:/(\d{1,2}))?$""").find(value) ?: return false
        return (1..4).all { m.groupValues[it].toInt() <= 255 } && (m.groupValues[5].isEmpty() || m.groupValues[5].toInt() <= 32)
    }

    fun isIpv6(value: String): Boolean {
        val parts = value.split('/')
        val address = parts.first()
        if (parts.size > 2 || ':' !in address || !Regex("^[0-9a-fA-F:]+$").matches(address)) return false
        if (address.split("::").size > 2 || ":::" in address) return false
        if (address.split(':').any { it.length > 4 }) return false
        return parts.size == 1 || (Regex("""^\d{1,3}$""").matches(parts[1]) && parts[1].toInt() <= 128)
    }

    /** The addresses of a list as typed: the good ones once each, and what is not an address. */
    fun addresses(text: String, family: String): Pair<List<String>, List<String>> {
        val items = mutableListOf<String>()
        val bad = mutableListOf<String>()
        for (raw in text.split(Regex("[\\s,;]+")).filter { it.isNotEmpty() }) {
            if (if (family == "ipv6") isIpv6(raw) else isIpv4(raw)) {
                if (raw !in items) items.add(raw)
            } else bad.add(raw)
        }
        return items to bad
    }

    fun isListName(name: String) = Regex("^[a-z][a-z0-9_]{0,30}$").matches(name)

    fun uses(name: String, rules: List<String>) = rules.count { Regex("@${Regex.escape(name)}(?![a-z0-9_])").containsMatchIn(it) }

    fun build(form: FwRuleForm, lists: List<FwSet> = emptyList()): FwBuilt {
        val port = form.port.filterNot { it.isWhitespace() }
        val source = form.source.trim()
        val comment = form.comment.trim().replace("\"", "")
        if ((form.proto == FwProto.ICMP || form.proto == FwProto.ANY) && port.isNotEmpty()) return FwBuilt(error = "portProto")
        if (port.isNotEmpty() && !Regex("""^\d{1,5}(,\d{1,5})*$""").matches(port)) return FwBuilt(error = "portFormat")
        val ports = if (port.isEmpty()) emptyList() else port.split(',')
        if (ports.any { it.toInt() !in 1..65535 }) return FwBuilt(error = "portRange")
        var saddr = ""
        if (source.startsWith("@")) {
            if (!Regex("^@[a-z][a-z0-9_]{0,30}$").matches(source)) return FwBuilt(error = "source")
            val set = lists.firstOrNull { it.name == source.drop(1) } ?: return FwBuilt(error = "list")
            saddr = "${if (set.family == "ipv6") "ip6" else "ip"} saddr $source"
        } else if (source.isNotEmpty()) {
            if (!Regex("""^[0-9a-fA-F:.]+(/\d{1,3})?$""").matches(source)) return FwBuilt(error = "source")
            saddr = "${if (':' in source) "ip6" else "ip"} saddr $source"
        }
        if (form.proto == FwProto.ANY && source.isEmpty() && comment.isEmpty()) return FwBuilt(error = "empty")
        val parts = mutableListOf<String>()
        if (saddr.isNotEmpty()) parts.add(saddr)
        when (form.proto) {
            FwProto.TCP, FwProto.UDP -> {
                val name = form.proto.name.lowercase()
                parts.add(if (ports.isEmpty()) "meta l4proto $name" else "$name dport ${if (ports.size > 1) "{ ${ports.joinToString(", ")} }" else ports[0]}")
            }
            FwProto.ICMP -> parts.add("ip protocol icmp")
            FwProto.ANY -> {}
        }
        parts.add("counter ${form.action.word}")
        if (comment.isNotEmpty()) parts.add("comment \"$comment\"")
        return FwBuilt(parts.joinToString(" "))
    }

    /** The form of a line, when the form can say all of it; otherwise the line is edited as it is. */
    fun form(text: String, lists: List<FwSet> = emptyList()): FwRuleForm? {
        val v = parse(stripLog(text))
        val proto = when (v.proto) {
            "TCP" -> FwProto.TCP
            "UDP" -> FwProto.UDP
            "ICMP" -> FwProto.ICMP
            "" -> FwProto.ANY
            else -> return null
        }
        if (v.action == FwVerdict.OTHER || v.extra.isNotEmpty() || v.iface.isNotEmpty() || ',' in v.source) return null
        val form = FwRuleForm(proto, v.port.filterNot { it.isWhitespace() }, v.source, v.action, v.comment)
        fun plain(rule: String) = normalized(stripLog(rule).replace(Regex("""\bcounter(?: packets \d+ bytes \d+)?"""), " "))
        val built = build(form, lists).text ?: return null
        return form.takeIf { plain(built) == plain(text) }
    }
}
