package app.linager.android.core

// Syntax highlighting of the file editor. The rules are the same as in ios/Sources/LinagerKit/Highlight.swift:
// a small scanner that finds comments, strings, numbers, keywords and keys, not a parser of the language.
// The language is chosen by the name of the file, as in app/frontend/src/lib/editor/languages.ts.

enum class TokenKind { COMMENT, STRING, NUMBER, KEYWORD, KEY }

/** A coloured piece of the text, `end` is not included. Offsets are UTF-16 units. */
data class Token(val start: Int, val end: Int, val kind: TokenKind)

enum class Language { PHP, HTML, CSS, JS, TS, JSON, YAML, XML, SQL, MARKDOWN, PYTHON, SHELL, NGINX, DOCKERFILE, TOML, PROPERTIES }

object Highlight {
    /** Longer texts are shown without highlighting, so typing stays quick. */
    const val MAX_LENGTH = 100_000

    private val byName = mapOf(
        ".bashrc" to Language.SHELL, ".profile" to Language.SHELL, ".bash_profile" to Language.SHELL, ".bash_aliases" to Language.SHELL,
        ".bash_logout" to Language.SHELL, ".zshrc" to Language.SHELL, ".zprofile" to Language.SHELL, "dockerfile" to Language.DOCKERFILE,
        ".env" to Language.PROPERTIES, "sshd_config" to Language.PROPERTIES, "ssh_config" to Language.PROPERTIES,
        "fstab" to Language.PROPERTIES, "hosts" to Language.PROPERTIES, "interfaces" to Language.PROPERTIES,
    )

    private val byExtension: Map<String, Language> = buildMap {
        fun add(language: Language, extensions: String) = extensions.split(' ').forEach { put(it, language) }
        add(Language.PHP, "php phtml php5 php7 inc")
        add(Language.HTML, "html htm xhtml vue")
        add(Language.CSS, "css scss less")
        add(Language.JS, "js mjs cjs jsx")
        add(Language.TS, "ts tsx")
        add(Language.JSON, "json jsonc")
        add(Language.YAML, "yml yaml")
        add(Language.XML, "xml svg xsl plist")
        add(Language.SQL, "sql")
        add(Language.MARKDOWN, "md markdown")
        add(Language.PYTHON, "py")
        add(Language.SHELL, "sh bash zsh")
        add(Language.TOML, "toml")
        add(Language.PROPERTIES, "ini cfg properties env service timer socket mount target desktop")
    }

    /** The language of a file, or null when it is a plain text file. */
    fun languageFor(path: String): Language? {
        val name = path.substringAfterLast('/').lowercase()
        byName[name]?.let { return it }
        if (name.endsWith(".conf") && "/nginx/" in path) return Language.NGINX
        if (name == "nginx.conf") return Language.NGINX
        if (name.startsWith("dockerfile.") || name.endsWith(".dockerfile")) return Language.DOCKERFILE
        if ('.' in name) byExtension[name.substringAfterLast('.')]?.let { return it }
        return if (name.endsWith(".conf")) Language.PROPERTIES else null
    }

    fun tokens(text: String, language: Language?): List<Token> {
        if (language == null || text.length > MAX_LENGTH) return emptyList()
        val scanner = Scanner(text)
        when (language) {
            Language.HTML -> scanner.markup(0, text.length, html = true)
            Language.XML -> scanner.markup(0, text.length, html = false)
            Language.PHP -> scanner.php()
            Language.MARKDOWN -> scanner.markdown()
            else -> scanner.code(0, text.length, language)
        }
        return scanner.found
    }

    private fun words(list: String): Set<String> = list.split(' ').toHashSet()

    private val shell = words("if then else elif fi for while until do done case esac in function return local export readonly declare unset shift break continue exit source set eval exec trap true false")
    private val python = words("False None True and as assert async await break class continue def del elif else except finally for from global if import in is lambda nonlocal not or pass raise return try while with yield self match case")
    private val js = words("async await break case catch class const continue debugger default delete do else export extends false finally for from function if import in instanceof let new null of return static super switch this throw true try typeof undefined var void while with yield")
    private val ts = js + words("abstract any as boolean declare enum implements interface keyof namespace never number private protected public readonly string type unknown")
    private val php = words("abstract and array as break case catch class clone const continue declare default do echo else elseif empty endfor endforeach endif endswitch endwhile enum extends false final finally fn for foreach function global goto if implements include include_once instanceof insteadof interface isset list match namespace new null or print private protected public readonly require require_once return static switch throw trait true try unset use var while xor yield")
    private val sql = words("add all alter and any as asc begin between by case check column commit constraint create cross database default delete desc distinct drop else end exists false foreign from full function grant group having if in index inner insert into is join key left like limit not null offset on or order outer primary references returning revoke right rollback select set table then trigger true union unique update using values view when where with")
    private val docker = words("from run cmd label maintainer expose env add copy entrypoint volume user workdir arg onbuild stopsignal healthcheck shell")
    private val switches = words("true false yes no on off null")

    private fun keywords(language: Language): Set<String> = when (language) {
        Language.SHELL -> shell
        Language.PYTHON -> python
        Language.JS -> js
        Language.TS -> ts
        Language.PHP -> php
        Language.SQL -> sql
        Language.JSON -> words("true false null")
        Language.TOML -> words("true false")
        Language.YAML, Language.PROPERTIES, Language.NGINX -> switches
        Language.CSS -> words("important")
        else -> emptySet()
    }

    private class Scanner(val text: String) {
        val found = ArrayList<Token>()

        fun add(start: Int, end: Int, kind: TokenKind) {
            if (end > start) found.add(Token(start, end, kind))
        }

        fun at(i: Int, end: Int): Char = if (i in 0 until end) text[i] else '\u0000'

        fun starts(i: Int, end: Int, prefix: String): Boolean = i + prefix.length <= end && text.startsWith(prefix, i)

        fun lineEnd(i: Int, end: Int): Int {
            val n = text.indexOf('\n', i)
            return if (n < 0 || n > end) end else n
        }

        /** The position after `close`, or the end when it never comes. */
        fun after(close: String, from: Int, end: Int): Int {
            val n = text.indexOf(close, from)
            return if (n < 0 || n + close.length > end) end else n + close.length
        }

        /** The end of a quoted string that opens at `i`; without `multiline` it also ends with its line. */
        fun quoted(i: Int, end: Int, escapes: Boolean, multiline: Boolean): Int {
            val quote = text[i]
            var j = i + 1
            while (j < end) {
                val c = text[j]
                if (c == '\\' && escapes) {
                    j += 2
                    continue
                }
                if (c == quote) return j + 1
                if (c == '\n' && !multiline) return j
                j++
            }
            return end
        }

        fun skipSpaces(i: Int, end: Int): Int {
            var j = i
            while (j < end && (text[j] == ' ' || text[j] == '\t')) j++
            return j
        }

        // The head of a line: what is a key, a section or an instruction only there. Returns where to go on from.
        fun head(i: Int, end: Int, language: Language): Int {
            var j = skipSpaces(i, end)
            val stop = lineEnd(j, end)
            if (j >= stop) return j
            when (language) {
                Language.PROPERTIES -> {
                    if (text[j] == '#' || text[j] == ';') {
                        add(j, stop, TokenKind.COMMENT)
                        return stop
                    }
                    if (text[j] == '[') {
                        val close = text.indexOf(']', j)
                        val to = if (close in j until stop) close + 1 else stop
                        add(j, to, TokenKind.KEYWORD)
                        return to
                    }
                    var k = j
                    while (k < stop && text[k] != ' ' && text[k] != '\t' && text[k] != '=' && text[k] != ':' && text[k] != '"' && text[k] != '\'') k++
                    add(j, k, TokenKind.KEY)
                    return k
                }
                Language.TOML -> {
                    if (text[j] == '[') {
                        val close = text.lastIndexOf(']', stop - 1)
                        val to = if (close > j) close + 1 else stop
                        add(j, to, TokenKind.KEYWORD)
                        return to
                    }
                    if (text[j] == '#') return j
                    val equals = text.indexOf('=', j)
                    if (equals < 0 || equals >= stop) return j
                    var k = equals
                    while (k > j && (text[k - 1] == ' ' || text[k - 1] == '\t')) k--
                    add(j, k, TokenKind.KEY)
                    return equals
                }
                Language.YAML -> {
                    while (j < stop && text[j] == '-' && (j + 1 >= stop || text[j + 1] == ' ')) j = skipSpaces(j + 1, end)
                    if (j >= stop) return j
                    val first = text[j]
                    if (first == '#' || first == '{' || first == '[') return j
                    var k = j
                    if (first == '"' || first == '\'') {
                        k = quoted(j, stop, escapes = first == '"', multiline = false)
                        if (at(k, stop) != ':') return j
                    } else {
                        while (k < stop) {
                            if (text[k] == ':' && (k + 1 >= stop || text[k + 1] == ' ' || text[k + 1] == '\t' || text[k + 1] == '\r')) break
                            if (text[k] == '#' && k > j && text[k - 1] == ' ') return j
                            k++
                        }
                        if (k >= stop) return j
                    }
                    add(j, k, TokenKind.KEY)
                    return k + 1
                }
                Language.NGINX, Language.DOCKERFILE -> {
                    if (!text[j].isLetter()) return j
                    var k = j
                    while (k < stop && (text[k].isLetterOrDigit() || text[k] == '_')) k++
                    if (language == Language.NGINX || text.substring(j, k).lowercase() in docker) add(j, k, TokenKind.KEYWORD)
                    return k
                }
                else -> return j
            }
        }

        fun commentStarts(i: Int, end: Int, language: Language): Boolean {
            val c = text[i]
            val before = if (i == 0) '\n' else text[i - 1]
            val open = before == '\n' || before == ' ' || before == '\t'
            return when (language) {
                Language.PHP -> c == '#' || starts(i, end, "//")
                Language.JS, Language.TS, Language.JSON -> starts(i, end, "//")
                Language.SQL -> starts(i, end, "--") || (c == '#' && open)
                Language.PYTHON, Language.TOML -> c == '#'
                Language.SHELL -> c == '#' && (open || before == ';')
                Language.NGINX -> c == '#' && (open || before == ';' || before == '{' || before == '}')
                Language.YAML -> c == '#' && open
                // only whole lines, which head() has already taken
                else -> false
            }
        }

        /** Code of one language from `from` to `end`. For PHP it stops at the closing tag and returns its position. */
        fun code(from: Int, end: Int, language: Language): Int {
            val keywords = keywords(language)
            val block = language == Language.JS || language == Language.TS || language == Language.PHP || language == Language.CSS || language == Language.SQL
            val dashed = language !in listOf(Language.JS, Language.TS, Language.PHP, Language.PYTHON, Language.SQL)
            val variables = language == Language.SHELL || language == Language.PHP || language == Language.NGINX ||
                language == Language.DOCKERFILE || language == Language.PROPERTIES
            var i = from
            var lineStart = from == 0 || text[from - 1] == '\n'
            while (i < end) {
                if (lineStart) {
                    lineStart = false
                    val next = head(i, end, language)
                    if (next > i) {
                        i = next
                        continue
                    }
                }
                val c = text[i]
                if (c == '\n') {
                    lineStart = true
                    i++
                    continue
                }
                if (language == Language.PHP && starts(i, end, "?>")) return i
                if (block && starts(i, end, "/*")) {
                    val to = after("*/", i + 2, end)
                    add(i, to, TokenKind.COMMENT)
                    i = to
                    continue
                }
                // a Dockerfile comment is a whole line
                if (language == Language.DOCKERFILE && c == '#' && text.substring(text.lastIndexOf('\n', i) + 1, i).isBlank()) {
                    val to = lineEnd(i, end)
                    add(i, to, TokenKind.COMMENT)
                    i = to
                    continue
                }
                if (commentStarts(i, end, language)) {
                    var to = lineEnd(i, end)
                    if (language == Language.PHP) {
                        val tag = text.indexOf("?>", i)
                        if (tag in i until to) to = tag
                    }
                    add(i, to, TokenKind.COMMENT)
                    i = to
                    continue
                }
                if (c == '"' || c == '\'' || (c == '`' && (language == Language.JS || language == Language.TS || language == Language.SHELL))) {
                    val apostrophe = c == '\'' && i > 0 && text[i - 1].isLetterOrDigit() &&
                        language in listOf(Language.PROPERTIES, Language.YAML, Language.SHELL, Language.NGINX, Language.DOCKERFILE)
                    if (apostrophe) {
                        i++
                        continue
                    }
                    val to = if (language == Language.PYTHON && starts(i, end, "$c$c$c")) {
                        after("$c$c$c", i + 3, end)
                    } else {
                        val escapes = c != '\'' || language in listOf(Language.PHP, Language.JS, Language.TS, Language.PYTHON, Language.JSON, Language.CSS)
                        quoted(i, end, escapes, multiline = c == '`' && language != Language.SHELL)
                    }
                    val key = language == Language.JSON && at(skipSpaces(to, end), end) == ':'
                    add(i, to, if (key) TokenKind.KEY else TokenKind.STRING)
                    i = to
                    continue
                }
                if (c == '$' && variables) {
                    var j = i + 1
                    if (at(j, end) == '{') {
                        val close = text.indexOf('}', j)
                        j = if (close >= 0 && close < lineEnd(j, end)) close + 1 else j + 1
                    } else {
                        while (j < end && (text[j].isLetterOrDigit() || text[j] == '_')) j++
                    }
                    if (j > i + 1) add(i, j, TokenKind.KEY)
                    i = j
                    continue
                }
                if (c.isLetter() || c == '_') {
                    var j = i + 1
                    while (j < end && (text[j].isLetterOrDigit() || text[j] == '_' || (dashed && text[j] == '-'))) j++
                    val word = text.substring(i, j)
                    if (language == Language.CSS && property(i, j, end)) add(i, j, TokenKind.KEY)
                    else if ((if (language == Language.SQL) word.lowercase() else word) in keywords) add(i, j, TokenKind.KEYWORD)
                    else if (language == Language.DOCKERFILE && word.equals("as", ignoreCase = true)) add(i, j, TokenKind.KEYWORD)
                    i = j
                    continue
                }
                if (c.isDigit()) {
                    var j = i + 1
                    while (j < end && (text[j].isLetterOrDigit() || text[j] == '_' || (text[j] == '.' && at(j + 1, end).isDigit()))) j++
                    add(i, j, TokenKind.NUMBER)
                    i = j
                    continue
                }
                // a CSS name that starts with a dash: a custom property or a vendor one
                if (c == '-' && language == Language.CSS) {
                    var j = i + 1
                    while (j < end && (text[j].isLetterOrDigit() || text[j] == '_' || text[j] == '-')) j++
                    if (property(i, j, end)) add(i, j, TokenKind.KEY)
                    i = j
                    continue
                }
                i++
            }
            return end
        }

        /** `name:` that begins a declaration of CSS, not a selector with a pseudo class. */
        fun property(start: Int, stop: Int, end: Int): Boolean {
            if (at(skipSpaces(stop, end), end) != ':') return false
            var j = start - 1
            while (j >= 0 && (text[j] == ' ' || text[j] == '\t')) j--
            if (j >= 0 && text[j] != '\n' && text[j] != '{' && text[j] != ';') return false
            var k = stop
            while (k < end && text[k] != '\n' && text[k] != ';' && text[k] != '}') {
                if (text[k] == '{') return false
                k++
            }
            return true
        }

        fun markup(from: Int, end: Int, html: Boolean) {
            var i = from
            while (i < end) {
                if (text[i] != '<') {
                    i++
                    continue
                }
                if (starts(i, end, "<!--")) {
                    val to = after("-->", i + 4, end)
                    add(i, to, TokenKind.COMMENT)
                    i = to
                    continue
                }
                var j = i + 1
                val closing = at(j, end) == '/'
                if (closing || at(j, end) == '!' || at(j, end) == '?') j++
                if (!at(j, end).isLetter()) {
                    i++
                    continue
                }
                var k = j
                while (k < end && (text[k].isLetterOrDigit() || text[k] == '-' || text[k] == ':' || text[k] == '_' || text[k] == '.')) k++
                val name = text.substring(j, k).lowercase()
                add(j, k, TokenKind.KEY)
                while (k < end && text[k] != '>' && text[k] != '<') {
                    val c = text[k]
                    if (c == '"' || c == '\'') {
                        val to = quoted(k, end, escapes = false, multiline = true)
                        add(k, to, TokenKind.STRING)
                        k = to
                    } else if (c.isLetter() || c == '_' || c == ':') {
                        var m = k + 1
                        while (m < end && (text[m].isLetterOrDigit() || text[m] == '-' || text[m] == ':' || text[m] == '_' || text[m] == '.')) m++
                        add(k, m, TokenKind.KEYWORD)
                        k = m
                    } else k++
                }
                i = if (at(k, end) == '>') k + 1 else k
                // the insides of <script> and <style>
                if (html && !closing && (name == "script" || name == "style") && at(i - 1, end) == '>' && at(i - 2, end) != '/') {
                    val n = text.indexOf("</$name", i, ignoreCase = true)
                    val stop = if (n < 0 || n > end) end else n
                    code(i, stop, if (name == "script") Language.JS else Language.CSS)
                    i = stop
                }
            }
        }

        // HTML with PHP inside: <?php … ?>
        fun php() {
            var i = 0
            while (i < text.length) {
                val open = text.indexOf("<?", i)
                if (open < 0 || starts(open, text.length, "<?xml")) {
                    markup(i, text.length, html = true)
                    return
                }
                markup(i, open, html = true)
                val inside = open + if (starts(open, text.length, "<?php")) 5 else if (starts(open, text.length, "<?=")) 3 else 2
                add(open, inside, TokenKind.KEYWORD)
                val close = code(inside, text.length, Language.PHP)
                if (close >= text.length) return
                add(close, close + 2, TokenKind.KEYWORD)
                i = close + 2
            }
        }

        fun markdown() {
            var i = 0
            var fenced = false
            val end = text.length
            while (i < end) {
                val stop = lineEnd(i, end)
                val j = skipSpaces(i, stop)
                if (starts(j, stop, "```") || starts(j, stop, "~~~")) {
                    fenced = !fenced
                    add(j, stop, TokenKind.STRING)
                } else if (fenced) {
                    add(i, stop, TokenKind.STRING)
                } else {
                    var hashes = 0
                    while (at(j + hashes, stop) == '#') hashes++
                    if (hashes in 1..6 && at(j + hashes, stop) == ' ') add(j, stop, TokenKind.KEY)
                    else if (at(j, stop) == '>') add(j, stop, TokenKind.COMMENT)
                    else {
                        var k = j
                        if ((at(k, stop) == '-' || at(k, stop) == '*' || at(k, stop) == '+') && at(k + 1, stop) == ' ') {
                            add(k, k + 1, TokenKind.KEYWORD)
                            k++
                        } else {
                            var m = k
                            while (at(m, stop).isDigit()) m++
                            if (m > k && at(m, stop) == '.' && at(m + 1, stop) == ' ') {
                                add(k, m + 1, TokenKind.KEYWORD)
                                k = m + 1
                            }
                        }
                        while (k < stop) {
                            if (text[k] == '`') {
                                val close = text.indexOf('`', k + 1)
                                if (close in (k + 1) until stop) {
                                    add(k, close + 1, TokenKind.STRING)
                                    k = close + 1
                                    continue
                                }
                            }
                            k++
                        }
                    }
                }
                i = stop + 1
            }
        }
    }
}
