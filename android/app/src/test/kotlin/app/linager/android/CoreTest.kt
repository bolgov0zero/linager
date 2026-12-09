package app.linager.android

import app.linager.android.core.*
import org.junit.Assert.assertEquals
import org.junit.Test

class CoreTest {
    private fun card(sample: Sample, online: Boolean = true) = ServerCard("a", "a", "", "Debian", online = online, sample = sample)

    @Test
    fun levels() {
        assertEquals(Level.OK, levelOf(card(Sample(75.0, 85.0, 80.0, updates = 9))))
        assertEquals(Level.WARN, levelOf(card(Sample(76.0, 10.0))))
        assertEquals(Level.WARN, levelOf(card(Sample(1.0, 1.0, updates = 10))))
        assertEquals(Level.CRIT, levelOf(card(Sample(91.0, 1.0))))
        assertEquals(Level.OFF, levelOf(card(Sample(99.0, 99.0), online = false)))
    }

    @Test
    fun chips() {
        val all = chipsFor(card(Sample(1.0, 1.0, failedServices = 2, rebootRequired = true, updates = 3, imageUpdates = 5)), AgentFlag.AVAILABLE)
        assertEquals(listOf(ChipId.FAILED, ChipId.REBOOT, ChipId.UPDATES, ChipId.IMAGES, ChipId.AGENT_UPDATE), all.map { it.id })
        assertEquals(listOf(ChipTone.CRIT, ChipTone.WARN, ChipTone.INFO, ChipTone.WARN, ChipTone.WARN), all.map { it.tone })
        assertEquals(listOf(ChipId.OFFLINE, ChipId.UPDATES), chipsFor(card(Sample(1.0, 1.0, updates = 20), online = false)).map { it.id })
    }

    @Test
    fun treeOfTheDemo() {
        val rows = folderRows(Demo.cards, { it.folderId }, Demo.folders, collapsed = setOf(1L))
        val heads = rows.filterIsInstance<FolderRow.Head>()
        assertEquals(listOf("Production", "Staging", "Дом", "Клиенты", "Альфа", "Бета"), heads.map { it.name })
        assertEquals(5, heads.first().count)
        assertEquals(8, rows.filterIsInstance<FolderRow.Record<ServerCard>>().size)
        assertEquals(setOf(6L, 7L, 8L), subtree(Demo.folders, 6))
    }

    @Test
    fun theServerDecidesWhatIsAProblem() {
        val hot = card(Sample(95.0, 1.0)).copy(problems = emptyList()) // the colour says trouble, the server says it does not count
        val quiet = card(Sample(1.0, 1.0)).copy(problems = listOf("img"))
        val off = card(Sample(1.0, 1.0), online = false).copy(problems = emptyList())
        val cards = listOf(hot, quiet, off)
        assertEquals(listOf(quiet), cards.filter { passes(it, DashboardFilter.PROBLEMS) })
        assertEquals(1, summarize(cards).problems)
        // an older server sends no list: the colours decide, as they always did
        assertEquals(true, isProblem(card(Sample(95.0, 1.0))))
        assertEquals(false, isProblem(card(Sample(1.0, 1.0))))
        val parsed = Wire.decodeFromString(ServerCard.serializer(), """{"id":"a","problems":["cpu","disk"]}""")
        assertEquals(listOf("cpu", "disk"), parsed.problems)
        assertEquals(null, Wire.decodeFromString(ServerCard.serializer(), """{"id":"b"}""").problems)
    }

    @Test
    fun totalsOfTheDemo() {
        assertEquals(Totals(13, 11, 2, 6), summarize(Demo.cards))
    }

    @Test
    fun times() {
        val now = 1_795_601_730_000L // 2026-11-25T10:15:30Z
        assertEquals(30L, secondsSince("2026-11-25T10:15:00Z", now))
        assertEquals(30L, secondsSince("2026-11-25T10:15:00.123456789Z", now))
        assertEquals(30L, secondsSince("2026-11-25T13:15:00+03:00", now))
        assertEquals(null, secondsSince("yesterday", now))
        assertEquals(null, secondsSince(null, now))
    }

    @Test
    fun text() {
        assertEquals("Debian 12", shortOs("Debian GNU/Linux 12 (bookworm)"))
        assertEquals("1.5 MB", formatBytes(1_572_864, step = 1024))
        assertEquals("17.2 GB", formatBytes(17_179_869_184))
        assertEquals("40 d 12 h", formatDuration(3_500_000, ru = false))
        assertEquals("3 ч", formatDuration(10_800, ru = true, units = 1))
    }
}
