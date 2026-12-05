import Foundation
import Testing
@testable import LinagerKit

// The samples are the same as in android/app/src/test/kotlin/app/linager/android/HighlightTest.kt.
@Suite("Highlighting")
struct HighlightTests {
    private func marks(_ text: String, _ language: CodeLanguage) -> [String] {
        let units = Array(text.utf16)
        return Highlight.tokens(text, language).map { "\($0.kind.rawValue):\(String(decoding: units[$0.start..<$0.end], as: UTF16.self))" }
    }

    @Test func languageByName() {
        let cases: [(String, CodeLanguage?)] = [
            ("/etc/nginx/sites-available/site.conf", .nginx), ("/etc/nginx/nginx.conf", .nginx),
            ("/etc/php/8.3/fpm/pool.d/www.conf", .properties), ("/srv/app/index.PHP", .php), ("/home/u/.bashrc", .shell),
            ("/srv/Dockerfile", .dockerfile), ("/srv/web.dockerfile", .dockerfile), ("/etc/systemd/system/x.service", .properties),
            ("/srv/compose.yml", .yaml), ("/etc/ssh/sshd_config", .properties), ("/var/log/syslog", nil), ("/srv/readme", nil), ("/srv/a.txt", nil),
        ]
        for (path, language) in cases { #expect(Highlight.language(for: path) == language, "\(path)") }
    }

    @Test func shell() {
        #expect(marks("#!/bin/sh\nif [ -d $HOME ]; then\n  echo \"a # b\" # note\nfi", .shell) ==
            ["comment:#!/bin/sh", "keyword:if", "key:$HOME", "keyword:then", "string:\"a # b\"", "comment:# note", "keyword:fi"])
        #expect(marks("echo it's ${#x 1", .shell).filter { $0.hasPrefix("number") } == ["number:1"])
        #expect(marks("echo it's fine", .shell).allSatisfy { !$0.hasPrefix("string") })
    }

    @Test func configurations() {
        #expect(marks("# comment\n[Service]\nExecStart=/usr/bin/x\nRestart = 5", .properties) ==
            ["comment:# comment", "keyword:[Service]", "key:ExecStart", "key:Restart", "number:5"])
        #expect(marks("server {\n    listen 80; # web\n    root /srv/$host;\n}", .nginx) ==
            ["keyword:server", "keyword:listen", "number:80", "comment:# web", "keyword:root", "key:$host"])
        #expect(marks("services:\n  image: \"nginx:1\"\n  ports:\n    - 80 # http\non: true", .yaml) ==
            ["key:services", "key:image", "string:\"nginx:1\"", "key:ports", "number:80", "comment:# http", "key:on", "keyword:true"])
        #expect(marks("[a]\nname = 'x' \ntrue", .toml) == ["keyword:[a]", "key:name", "string:'x'", "keyword:true"])
        #expect(marks("# base\nFROM debian AS build\nrun echo 1", .dockerfile) ==
            ["comment:# base", "keyword:FROM", "keyword:AS", "keyword:run", "number:1"])
    }

    @Test func code() {
        #expect(marks("{\"a\": 1, \"b\": \"c\", \"d\": null}", .json) ==
            ["key:\"a\"", "number:1", "key:\"b\"", "string:\"c\"", "key:\"d\"", "keyword:null"])
        #expect(marks("const s = `a\nb` // x\n/* y\n */ v2 = 2.5", .js) ==
            ["keyword:const", "string:`a\nb`", "comment:// x", "comment:/* y\n */", "number:2.5"])
        #expect(marks("def f():\n\"\"\"a\n# b\"\"\" # c", .python) == ["keyword:def", "string:\"\"\"a\n# b\"\"\"", "comment:# c"])
        #expect(marks("SELECT * FROM t -- all", .sql) == ["keyword:SELECT", "keyword:FROM", "comment:-- all"])
        #expect(marks("a:hover {\n  color: red !important;\n}", .css) == ["key:color", "keyword:important"])
    }

    @Test func markupAndMarkdown() {
        #expect(marks("<!-- c --><a href=\"/x\">it's \"text\"</a>", .html) ==
            ["comment:<!-- c -->", "key:a", "keyword:href", "string:\"/x\"", "key:a"])
        #expect(marks("<p><?php echo $a; // n ?></p>", .php) ==
            ["key:p", "keyword:<?php", "keyword:echo", "key:$a", "comment:// n ", "keyword:?>", "key:p"])
        #expect(marks("<script>let a = 1</script>", .html) == ["key:script", "keyword:let", "number:1", "key:script"])
        #expect(marks("# Title\n- a `x`\n```\n# not a title\n```\n> q", .markdown) ==
            ["key:# Title", "keyword:-", "string:`x`", "string:```", "string:# not a title", "string:```", "comment:> q"])
    }

    @Test func offsetsAreUTF16() {
        let token = Highlight.tokens("😀 'x'", .python)
        #expect(token == [CodeToken(start: 3, end: 6, kind: .string)])
        #expect(marks("ключ = значение # да", .toml) == ["key:ключ", "comment:# да"])
    }

    @Test func bounds() {
        #expect(Highlight.tokens(String(repeating: "a", count: Highlight.maxLength + 1), .js).isEmpty)
        #expect(Highlight.tokens("\"x", nil).isEmpty)
        // whatever is typed, the pieces stay in order and inside the text
        let odd = ["\"", "'", "/*", "<!--", "<a b=\"", "<?php \"", "```", "${", "$", "[", "a:\\", "\"\\", "<script>", "- ", "---", "= #"]
        for language in CodeLanguage.allCases {
            for text in odd.flatMap({ first in odd.map { "\(first)\n\($0)" } + [first] }) {
                var last = 0
                for t in Highlight.tokens(text, language) {
                    #expect(t.start >= last && t.end > t.start && t.end <= text.utf16.count, "\(language) \(text)")
                    last = t.end
                }
            }
        }
    }
}
