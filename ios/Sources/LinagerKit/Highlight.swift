import Foundation

// Syntax highlighting of the file editor. The rules are the same as in android/app/src/main/kotlin/app/linager/android/core/Highlight.kt:
// a small scanner that finds comments, strings, numbers, keywords and keys, not a parser of the language.
// The language is chosen by the name of the file, as in app/frontend/src/lib/editor/languages.ts.

public enum CodeTokenKind: String, Sendable { case comment, string, number, keyword, key }

/// A coloured piece of the text, `end` is not included. Offsets are UTF-16 units, the ones of NSAttributedString.
public struct CodeToken: Equatable, Sendable {
    public let start: Int
    public let end: Int
    public let kind: CodeTokenKind
}

public enum CodeLanguage: CaseIterable, Sendable {
    case php, html, css, js, ts, json, yaml, xml, sql, markdown, python, shell, nginx, dockerfile, toml, properties
}

public enum Highlight {
    /// Longer texts are shown without highlighting, so typing stays quick.
    public static let maxLength = 100_000

    private static let byName: [String: CodeLanguage] = [
        ".bashrc": .shell, ".profile": .shell, ".bash_profile": .shell, ".bash_aliases": .shell, ".bash_logout": .shell,
        ".zshrc": .shell, ".zprofile": .shell, "dockerfile": .dockerfile, ".env": .properties, "sshd_config": .properties,
        "ssh_config": .properties, "fstab": .properties, "hosts": .properties, "interfaces": .properties,
    ]

    private static let byExtension: [String: CodeLanguage] = {
        var map: [String: CodeLanguage] = [:]
        func add(_ language: CodeLanguage, _ extensions: String) {
            for e in extensions.split(separator: " ") { map[String(e)] = language }
        }
        add(.php, "php phtml php5 php7 inc")
        add(.html, "html htm xhtml vue")
        add(.css, "css scss less")
        add(.js, "js mjs cjs jsx")
        add(.ts, "ts tsx")
        add(.json, "json jsonc")
        add(.yaml, "yml yaml")
        add(.xml, "xml svg xsl plist")
        add(.sql, "sql")
        add(.markdown, "md markdown")
        add(.python, "py")
        add(.shell, "sh bash zsh")
        add(.toml, "toml")
        add(.properties, "ini cfg properties env service timer socket mount target desktop")
        return map
    }()

    /// The language of a file, or nil when it is a plain text file.
    public static func language(for path: String) -> CodeLanguage? {
        let name = String(path.split(separator: "/", omittingEmptySubsequences: false).last ?? "").lowercased()
        if let l = byName[name] { return l }
        if name.hasSuffix(".conf") && path.contains("/nginx/") { return .nginx }
        if name == "nginx.conf" { return .nginx }
        if name.hasPrefix("dockerfile.") || name.hasSuffix(".dockerfile") { return .dockerfile }
        if let dot = name.lastIndex(of: "."), let l = byExtension[String(name[name.index(after: dot)...])] { return l }
        return name.hasSuffix(".conf") ? .properties : nil
    }

    public static func tokens(_ text: String, _ language: CodeLanguage?) -> [CodeToken] {
        guard let language, text.utf16.count <= maxLength else { return [] }
        var scanner = Scanner(text: Array(text.utf16))
        let end = scanner.text.count
        switch language {
        case .html: scanner.markup(0, end, html: true)
        case .xml: scanner.markup(0, end, html: false)
        case .php: scanner.php()
        case .markdown: scanner.markdown()
        default: _ = scanner.code(0, end, language)
        }
        return scanner.found
    }

    private static func words(_ list: String) -> Set<String> { Set(list.split(separator: " ").map(String.init)) }

    private static let shellWords = words("if then else elif fi for while until do done case esac in function return local export readonly declare unset shift break continue exit source set eval exec trap true false")
    private static let pythonWords = words("False None True and as assert async await break class continue def del elif else except finally for from global if import in is lambda nonlocal not or pass raise return try while with yield self match case")
    private static let jsWords = words("async await break case catch class const continue debugger default delete do else export extends false finally for from function if import in instanceof let new null of return static super switch this throw true try typeof undefined var void while with yield")
    private static let tsWords = jsWords.union(words("abstract any as boolean declare enum implements interface keyof namespace never number private protected public readonly string type unknown"))
    private static let phpWords = words("abstract and array as break case catch class clone const continue declare default do echo else elseif empty endfor endforeach endif endswitch endwhile enum extends false final finally fn for foreach function global goto if implements include include_once instanceof insteadof interface isset list match namespace new null or print private protected public readonly require require_once return static switch throw trait true try unset use var while xor yield")
    private static let sqlWords = words("add all alter and any as asc begin between by case check column commit constraint create cross database default delete desc distinct drop else end exists false foreign from full function grant group having if in index inner insert into is join key left like limit not null offset on or order outer primary references returning revoke right rollback select set table then trigger true union unique update using values view when where with")
    fileprivate static let dockerWords = words("from run cmd label maintainer expose env add copy entrypoint volume user workdir arg onbuild stopsignal healthcheck shell")
    private static let switchWords = words("true false yes no on off null")

    fileprivate static func keywords(_ language: CodeLanguage) -> Set<String> {
        switch language {
        case .shell: shellWords
        case .python: pythonWords
        case .js: jsWords
        case .ts: tsWords
        case .php: phpWords
        case .sql: sqlWords
        case .json: words("true false null")
        case .toml: words("true false")
        case .yaml, .properties, .nginx: switchWords
        case .css: words("important")
        default: []
        }
    }
}

private let newline: UInt16 = 10, space: UInt16 = 32, tab: UInt16 = 9, backslash: UInt16 = 92
private let doubleQuote: UInt16 = 34, singleQuote: UInt16 = 39, backtick: UInt16 = 96
private let hash: UInt16 = 35, dollar: UInt16 = 36, semicolon: UInt16 = 59, colon: UInt16 = 58, equals: UInt16 = 61
private let dash: UInt16 = 45, underscore: UInt16 = 95, dot: UInt16 = 46, slash: UInt16 = 47, less: UInt16 = 60, greater: UInt16 = 62
private let openBrace: UInt16 = 123, closeBrace: UInt16 = 125, openBracket: UInt16 = 91, closeBracket: UInt16 = 93
private let bang: UInt16 = 33, question: UInt16 = 63, star: UInt16 = 42, plus: UInt16 = 43

private func isLetter(_ c: UInt16) -> Bool {
    if c < 128 { return (65...90).contains(c) || (97...122).contains(c) }
    return Unicode.Scalar(c)?.properties.isAlphabetic ?? false
}

private func isDigit(_ c: UInt16) -> Bool { (48...57).contains(c) }
private func isWord(_ c: UInt16) -> Bool { isLetter(c) || isDigit(c) || c == underscore }
private func isName(_ c: UInt16) -> Bool { isWord(c) || c == dash || c == colon || c == dot }

private struct Scanner {
    let text: [UInt16]
    var found: [CodeToken] = []

    init(text: [UInt16]) { self.text = text }

    mutating func add(_ start: Int, _ end: Int, _ kind: CodeTokenKind) {
        if end > start { found.append(CodeToken(start: start, end: end, kind: kind)) }
    }

    func at(_ i: Int, _ end: Int) -> UInt16 { i >= 0 && i < end ? text[i] : 0 }

    func starts(_ i: Int, _ end: Int, _ prefix: String, anyCase: Bool = false) -> Bool {
        var j = i
        for u in prefix.utf16 {
            if j >= end { return false }
            var c = text[j]
            if anyCase, (65...90).contains(c) { c += 32 }
            if c != u { return false }
            j += 1
        }
        return true
    }

    func index(of c: UInt16, from: Int, to end: Int) -> Int? {
        var i = max(from, 0)
        while i < end {
            if text[i] == c { return i }
            i += 1
        }
        return nil
    }

    func index(of word: String, from: Int, to end: Int, anyCase: Bool = false) -> Int? {
        var i = max(from, 0)
        while i < end {
            if starts(i, end, word, anyCase: anyCase) { return i }
            i += 1
        }
        return nil
    }

    func string(_ start: Int, _ end: Int) -> String { String(decoding: text[start..<end], as: UTF16.self) }

    func lineEnd(_ i: Int, _ end: Int) -> Int { index(of: newline, from: i, to: end) ?? end }

    /// The position after `close`, or the end when it never comes.
    func after(_ close: String, _ from: Int, _ end: Int) -> Int {
        guard let n = index(of: close, from: from, to: end) else { return end }
        return n + close.utf16.count
    }

    /// The end of a quoted string that opens at `i`; without `multiline` it also ends with its line.
    func quoted(_ i: Int, _ end: Int, escapes: Bool, multiline: Bool) -> Int {
        let quote = text[i]
        var j = i + 1
        while j < end {
            let c = text[j]
            if c == backslash && escapes {
                j += 2
                continue
            }
            if c == quote { return j + 1 }
            if c == newline && !multiline { return j }
            j += 1
        }
        return end
    }

    func skipSpaces(_ i: Int, _ end: Int) -> Int {
        var j = i
        while j < end && (text[j] == space || text[j] == tab) { j += 1 }
        return j
    }

    // The head of a line: what is a key, a section or an instruction only there. Returns where to go on from.
    mutating func head(_ i: Int, _ end: Int, _ language: CodeLanguage) -> Int {
        var j = skipSpaces(i, end)
        let stop = lineEnd(j, end)
        if j >= stop { return j }
        switch language {
        case .properties:
            if text[j] == hash || text[j] == semicolon {
                add(j, stop, .comment)
                return stop
            }
            if text[j] == openBracket {
                let to = index(of: closeBracket, from: j, to: stop).map { $0 + 1 } ?? stop
                add(j, to, .keyword)
                return to
            }
            var k = j
            while k < stop && ![space, tab, equals, colon, doubleQuote, singleQuote].contains(text[k]) { k += 1 }
            add(j, k, .key)
            return k
        case .toml:
            if text[j] == openBracket {
                var close = stop - 1
                while close > j && text[close] != closeBracket { close -= 1 }
                let to = close > j ? close + 1 : stop
                add(j, to, .keyword)
                return to
            }
            if text[j] == hash { return j }
            guard let sign = index(of: equals, from: j, to: stop) else { return j }
            var k = sign
            while k > j && (text[k - 1] == space || text[k - 1] == tab) { k -= 1 }
            add(j, k, .key)
            return sign
        case .yaml:
            while j < stop && text[j] == dash && (j + 1 >= stop || text[j + 1] == space) { j = skipSpaces(j + 1, end) }
            if j >= stop { return j }
            let first = text[j]
            if first == hash || first == openBrace || first == openBracket { return j }
            var k = j
            if first == doubleQuote || first == singleQuote {
                k = quoted(j, stop, escapes: first == doubleQuote, multiline: false)
                if at(k, stop) != colon { return j }
            } else {
                while k < stop {
                    if text[k] == colon && (k + 1 >= stop || [space, tab, 13].contains(text[k + 1])) { break }
                    if text[k] == hash && k > j && text[k - 1] == space { return j }
                    k += 1
                }
                if k >= stop { return j }
            }
            add(j, k, .key)
            return k + 1
        case .nginx, .dockerfile:
            if !isLetter(text[j]) { return j }
            var k = j
            while k < stop && isWord(text[k]) { k += 1 }
            if language == .nginx || Highlight.dockerWords.contains(string(j, k).lowercased()) { add(j, k, .keyword) }
            return k
        default:
            return j
        }
    }

    func commentStarts(_ i: Int, _ end: Int, _ language: CodeLanguage) -> Bool {
        let c = text[i]
        let before = i == 0 ? newline : text[i - 1]
        let open = before == newline || before == space || before == tab
        switch language {
        case .php: return c == hash || starts(i, end, "//")
        case .js, .ts, .json: return starts(i, end, "//")
        case .sql: return starts(i, end, "--") || (c == hash && open)
        case .python, .toml: return c == hash
        case .shell: return c == hash && (open || before == semicolon)
        case .nginx: return c == hash && (open || before == semicolon || before == openBrace || before == closeBrace)
        case .yaml: return c == hash && open
        // only whole lines, which head() has already taken
        default: return false
        }
    }

    /// Only spaces between the start of the line and `i`.
    func atLineStart(_ i: Int) -> Bool {
        var j = i - 1
        while j >= 0 && (text[j] == space || text[j] == tab) { j -= 1 }
        return j < 0 || text[j] == newline
    }

    /// Code of one language from `from` to `end`. For PHP it stops at the closing tag and returns its position.
    mutating func code(_ from: Int, _ end: Int, _ language: CodeLanguage) -> Int {
        let keywords = Highlight.keywords(language)
        let block = [.js, .ts, .php, .css, .sql].contains(language)
        let dashed = ![.js, .ts, .php, .python, .sql].contains(language)
        let variables = [.shell, .php, .nginx, .dockerfile, .properties].contains(language)
        var i = from
        var lineStart = from == 0 || text[from - 1] == newline
        while i < end {
            if lineStart {
                lineStart = false
                let next = head(i, end, language)
                if next > i {
                    i = next
                    continue
                }
            }
            let c = text[i]
            if c == newline {
                lineStart = true
                i += 1
                continue
            }
            if language == .php && starts(i, end, "?>") { return i }
            if block && starts(i, end, "/*") {
                let to = after("*/", i + 2, end)
                add(i, to, .comment)
                i = to
                continue
            }
            // a Dockerfile comment is a whole line
            if language == .dockerfile && c == hash && atLineStart(i) {
                let to = lineEnd(i, end)
                add(i, to, .comment)
                i = to
                continue
            }
            if commentStarts(i, end, language) {
                var to = lineEnd(i, end)
                if language == .php, let tag = index(of: "?>", from: i, to: to) { to = tag }
                add(i, to, .comment)
                i = to
                continue
            }
            if c == doubleQuote || c == singleQuote || (c == backtick && [.js, .ts, .shell].contains(language)) {
                let apostrophe = c == singleQuote && i > 0 && (isLetter(text[i - 1]) || isDigit(text[i - 1])) &&
                    [.properties, .yaml, .shell, .nginx, .dockerfile].contains(language)
                if apostrophe {
                    i += 1
                    continue
                }
                let to: Int
                if language == .python && at(i + 1, end) == c && at(i + 2, end) == c {
                    to = after(String(repeating: c == singleQuote ? "'" : "\"", count: 3), i + 3, end)
                } else {
                    let escapes = c != singleQuote || [.php, .js, .ts, .python, .json, .css].contains(language)
                    to = quoted(i, end, escapes: escapes, multiline: c == backtick && language != .shell)
                }
                let key = language == .json && at(skipSpaces(to, end), end) == colon
                add(i, to, key ? .key : .string)
                i = to
                continue
            }
            if c == dollar && variables {
                var j = i + 1
                if at(j, end) == openBrace {
                    if let close = index(of: closeBrace, from: j, to: lineEnd(j, end)) { j = close + 1 } else { j += 1 }
                } else {
                    while j < end && isWord(text[j]) { j += 1 }
                }
                if j > i + 1 { add(i, j, .key) }
                i = j
                continue
            }
            if isLetter(c) || c == underscore {
                var j = i + 1
                while j < end && (isWord(text[j]) || (dashed && text[j] == dash)) { j += 1 }
                let word = string(i, j)
                if language == .css && property(i, j, end) {
                    add(i, j, .key)
                } else if keywords.contains(language == .sql ? word.lowercased() : word) {
                    add(i, j, .keyword)
                } else if language == .dockerfile && word.lowercased() == "as" {
                    add(i, j, .keyword)
                }
                i = j
                continue
            }
            if isDigit(c) {
                var j = i + 1
                while j < end && (isWord(text[j]) || (text[j] == dot && isDigit(at(j + 1, end)))) { j += 1 }
                add(i, j, .number)
                i = j
                continue
            }
            // a CSS name that starts with a dash: a custom property or a vendor one
            if c == dash && language == .css {
                var j = i + 1
                while j < end && (isWord(text[j]) || text[j] == dash) { j += 1 }
                if property(i, j, end) { add(i, j, .key) }
                i = j
                continue
            }
            i += 1
        }
        return end
    }

    /// `name:` that begins a declaration of CSS, not a selector with a pseudo class.
    func property(_ start: Int, _ stop: Int, _ end: Int) -> Bool {
        if at(skipSpaces(stop, end), end) != colon { return false }
        var j = start - 1
        while j >= 0 && (text[j] == space || text[j] == tab) { j -= 1 }
        if j >= 0 && text[j] != newline && text[j] != openBrace && text[j] != semicolon { return false }
        var k = stop
        while k < end && text[k] != newline && text[k] != semicolon && text[k] != closeBrace {
            if text[k] == openBrace { return false }
            k += 1
        }
        return true
    }

    mutating func markup(_ from: Int, _ end: Int, html: Bool) {
        var i = from
        while i < end {
            if text[i] != less {
                i += 1
                continue
            }
            if starts(i, end, "<!--") {
                let to = after("-->", i + 4, end)
                add(i, to, .comment)
                i = to
                continue
            }
            var j = i + 1
            let closing = at(j, end) == slash
            if closing || at(j, end) == bang || at(j, end) == question { j += 1 }
            if !isLetter(at(j, end)) {
                i += 1
                continue
            }
            var k = j
            while k < end && isName(text[k]) { k += 1 }
            let name = string(j, k).lowercased()
            add(j, k, .key)
            while k < end && text[k] != greater && text[k] != less {
                let c = text[k]
                if c == doubleQuote || c == singleQuote {
                    let to = quoted(k, end, escapes: false, multiline: true)
                    add(k, to, .string)
                    k = to
                } else if isLetter(c) || c == underscore || c == colon {
                    var m = k + 1
                    while m < end && isName(text[m]) { m += 1 }
                    add(k, m, .keyword)
                    k = m
                } else {
                    k += 1
                }
            }
            i = at(k, end) == greater ? k + 1 : k
            // the insides of <script> and <style>
            if html && !closing && (name == "script" || name == "style") && at(i - 1, end) == greater && at(i - 2, end) != slash {
                let stop = index(of: "</\(name)", from: i, to: end, anyCase: true) ?? end
                _ = code(i, stop, name == "script" ? .js : .css)
                i = stop
            }
        }
    }

    // HTML with PHP inside: <?php … ?>
    mutating func php() {
        let end = text.count
        var i = 0
        while i < end {
            guard let open = index(of: "<?", from: i, to: end), !starts(open, end, "<?xml") else {
                markup(i, end, html: true)
                return
            }
            markup(i, open, html: true)
            let inside = open + (starts(open, end, "<?php") ? 5 : starts(open, end, "<?=") ? 3 : 2)
            add(open, inside, .keyword)
            let close = code(inside, end, .php)
            if close >= end { return }
            add(close, close + 2, .keyword)
            i = close + 2
        }
    }

    mutating func markdown() {
        var i = 0
        var fenced = false
        let end = text.count
        while i < end {
            let stop = lineEnd(i, end)
            let j = skipSpaces(i, stop)
            if starts(j, stop, "```") || starts(j, stop, "~~~") {
                fenced.toggle()
                add(j, stop, .string)
            } else if fenced {
                add(i, stop, .string)
            } else {
                var hashes = 0
                while at(j + hashes, stop) == hash { hashes += 1 }
                if (1...6).contains(hashes) && at(j + hashes, stop) == space {
                    add(j, stop, .key)
                } else if at(j, stop) == greater {
                    add(j, stop, .comment)
                } else {
                    var k = j
                    if [dash, star, plus].contains(at(k, stop)) && at(k + 1, stop) == space {
                        add(k, k + 1, .keyword)
                        k += 1
                    } else {
                        var m = k
                        while isDigit(at(m, stop)) { m += 1 }
                        if m > k && at(m, stop) == dot && at(m + 1, stop) == space {
                            add(k, m + 1, .keyword)
                            k = m + 1
                        }
                    }
                    while k < stop {
                        if text[k] == backtick, let close = index(of: backtick, from: k + 1, to: stop), close > k + 1 {
                            add(k, close + 1, .string)
                            k = close + 1
                            continue
                        }
                        k += 1
                    }
                }
            }
            i = stop + 1
        }
    }
}
