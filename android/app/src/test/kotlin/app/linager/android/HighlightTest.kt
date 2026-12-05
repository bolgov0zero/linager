package app.linager.android

import app.linager.android.core.Highlight
import app.linager.android.core.Language
import app.linager.android.core.TokenKind
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

// The samples are the same as in ios/Tests/LinagerKitTests/HighlightTests.swift.
class HighlightTest {
    private fun marks(text: String, language: Language): List<String> =
        Highlight.tokens(text, language).map { "${it.kind.name.lowercase()}:${text.substring(it.start, it.end)}" }

    @Test
    fun languageByName() {
        val cases = mapOf(
            "/etc/nginx/sites-available/site.conf" to Language.NGINX, "/etc/nginx/nginx.conf" to Language.NGINX,
            "/etc/php/8.3/fpm/pool.d/www.conf" to Language.PROPERTIES, "/srv/app/index.PHP" to Language.PHP,
            "/home/u/.bashrc" to Language.SHELL, "/srv/Dockerfile" to Language.DOCKERFILE, "/srv/web.dockerfile" to Language.DOCKERFILE,
            "/etc/systemd/system/x.service" to Language.PROPERTIES, "/srv/compose.yml" to Language.YAML, "/etc/ssh/sshd_config" to Language.PROPERTIES,
            "/var/log/syslog" to null, "/srv/readme" to null, "/srv/a.txt" to null,
        )
        cases.forEach { (path, language) -> assertEquals(path, language, Highlight.languageFor(path)) }
    }

    @Test
    fun shell() {
        assertEquals(
            listOf("comment:#!/bin/sh", "keyword:if", "key:\$HOME", "keyword:then", "string:\"a # b\"", "comment:# note", "keyword:fi"),
            marks("#!/bin/sh\nif [ -d \$HOME ]; then\n  echo \"a # b\" # note\nfi", Language.SHELL),
        )
        assertEquals(listOf("number:1"), marks("echo it's \${#x 1", Language.SHELL).filter { it.startsWith("number") })
        assertTrue(marks("echo it's fine", Language.SHELL).none { it.startsWith("string") })
    }

    @Test
    fun configurations() {
        assertEquals(
            listOf("comment:# comment", "keyword:[Service]", "key:ExecStart", "key:Restart", "number:5"),
            marks("# comment\n[Service]\nExecStart=/usr/bin/x\nRestart = 5", Language.PROPERTIES),
        )
        assertEquals(
            listOf("keyword:server", "keyword:listen", "number:80", "comment:# web", "keyword:root", "key:\$host"),
            marks("server {\n    listen 80; # web\n    root /srv/\$host;\n}", Language.NGINX),
        )
        assertEquals(
            listOf("key:services", "key:image", "string:\"nginx:1\"", "key:ports", "number:80", "comment:# http", "key:on", "keyword:true"),
            marks("services:\n  image: \"nginx:1\"\n  ports:\n    - 80 # http\non: true", Language.YAML),
        )
        assertEquals(listOf("keyword:[a]", "key:name", "string:'x'", "keyword:true"), marks("[a]\nname = 'x' \ntrue", Language.TOML))
        assertEquals(
            listOf("comment:# base", "keyword:FROM", "keyword:AS", "keyword:run", "number:1"),
            marks("# base\nFROM debian AS build\nrun echo 1", Language.DOCKERFILE),
        )
    }

    @Test
    fun code() {
        assertEquals(
            listOf("key:\"a\"", "number:1", "key:\"b\"", "string:\"c\"", "key:\"d\"", "keyword:null"),
            marks("{\"a\": 1, \"b\": \"c\", \"d\": null}", Language.JSON),
        )
        assertEquals(
            listOf("keyword:const", "string:`a\nb`", "comment:// x", "comment:/* y\n */", "number:2.5"),
            marks("const s = `a\nb` // x\n/* y\n */ v2 = 2.5", Language.JS),
        )
        assertEquals(listOf("keyword:def", "string:\"\"\"a\n# b\"\"\"", "comment:# c"), marks("def f():\n\"\"\"a\n# b\"\"\" # c", Language.PYTHON))
        assertEquals(listOf("keyword:SELECT", "keyword:FROM", "comment:-- all"), marks("SELECT * FROM t -- all", Language.SQL))
        assertEquals(listOf("key:color", "keyword:important"), marks("a:hover {\n  color: red !important;\n}", Language.CSS))
    }

    @Test
    fun markupAndMarkdown() {
        assertEquals(
            listOf("comment:<!-- c -->", "key:a", "keyword:href", "string:\"/x\"", "key:a"),
            marks("<!-- c --><a href=\"/x\">it's \"text\"</a>", Language.HTML),
        )
        assertEquals(
            listOf("key:p", "keyword:<?php", "keyword:echo", "key:\$a", "comment:// n ", "keyword:?>", "key:p"),
            marks("<p><?php echo \$a; // n ?></p>", Language.PHP),
        )
        assertEquals(
            listOf("key:script", "keyword:let", "number:1", "key:script"),
            marks("<script>let a = 1</script>", Language.HTML),
        )
        assertEquals(
            listOf("key:# Title", "keyword:-", "string:`x`", "string:```", "string:# not a title", "string:```", "comment:> q"),
            marks("# Title\n- a `x`\n```\n# not a title\n```\n> q", Language.MARKDOWN),
        )
    }

    @Test
    fun bounds() {
        assertTrue(Highlight.tokens("a".repeat(Highlight.MAX_LENGTH + 1), Language.JS).isEmpty())
        assertTrue(Highlight.tokens("\"x", null).isEmpty())
        // whatever is typed, the pieces stay in order and inside the text
        val odd = listOf("\"", "'", "/*", "<!--", "<a b=\"", "<?php \"", "```", "\${", "$", "[", "a:\\", "\"\\", "<script>", "- ", "---", "= #")
        Language.entries.forEach { language ->
            odd.flatMap { first -> odd.map { "$first\n$it" } + first }.forEach { text ->
                var last = 0
                Highlight.tokens(text, language).forEach {
                    assertTrue("$language $text $it", it.start >= last && it.end > it.start && it.end <= text.length)
                    last = it.end
                }
            }
        }
    }
}
