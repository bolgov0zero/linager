package app.linager.android

import app.linager.android.core.AgentFlag
import app.linager.android.core.Sample
import app.linager.android.core.ServerCard
import app.linager.android.core.WarnKind
import org.junit.Assert.assertEquals
import org.junit.Test

class AccountTest {
    @Test
    fun troubleFollowsTheLimitsOfTheServer() {
        val busy = ServerCard(id = "a", online = true, sample = Sample(cpu = 76.0, memPct = 85.0, diskPct = 81.0, updates = 10, imageUpdates = -1))
        assertEquals(setOf(WarnKind.CPU, WarnKind.DISK, WarnKind.UPD), WarnKind.trouble(busy, null))
        assertEquals(setOf(WarnKind.OFF), WarnKind.trouble(ServerCard(id = "b"), AgentFlag.AVAILABLE))
        assertEquals(setOf(WarnKind.AGENT), WarnKind.trouble(ServerCard(id = "c", online = true), AgentFlag.UNSUPPORTED))
    }
}
