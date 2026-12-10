package app.linager.android

import app.linager.android.core.*
import org.junit.Assert.*
import org.junit.Test

// The rules of "Role and access": the connection that is required, what is sent without the Devices section, and the tree.
class AccessRulesTest {
    private val folders = listOf(Folder(1, "Office"), Folder(2, "Books", 1), Folder(3, "Racks", 1), Folder(4, "Branch"))
    private val cards = listOf(
        ServerCard("a", folderId = 2), ServerCard("b", folderId = 2), ServerCard("c", folderId = 1),
        ServerCard("d", folderId = 3, tags = listOf(Tag(7, "prod"))), ServerCard("e"),
    )

    @Test fun aWayToConnectAndTheSection() {
        var d = AccessDraft(modules = listOf("files", "disk"))
        assertTrue(d.needsConnection)
        d = d.copy(modules = d.modules + "assistant_view", devices = false, quickSupport = true, qsTags = listOf(5))
        assertFalse(d.needsConnection)
        assertEquals(listOf("files", "assistant_view", "quicksupport"), d.access.modules)
        assertEquals(false, d.access.devices)
        assertNull(AccessDraft(role = UserRole.AUDITOR).access.devices)
        assertFalse(AccessDraft(role = UserRole.AUDITOR).needsConnection)
    }

    @Test fun theTreeIsFoldedAndAFolderCoversWhatIsUnderIt() {
        val tree = DeviceTree(folders, cards)
        fun ids(rows: List<DeviceTreeRow>) = rows.map { if (it is DeviceTreeRow.Branch) "f:${it.id}" else (it as DeviceTreeRow.Device).card.id }
        assertEquals(listOf("f:1", "f:4", "f:-1"), ids(tree.rows(emptySet(), "", "none")))
        assertEquals(listOf("f:1", "f:2", "f:3", "c", "f:4", "f:-1"), ids(tree.rows(setOf(1), "", "none")))
        assertEquals(listOf("f:1", "f:2", "a", "b"), ids(tree.rows(emptySet(), "books", "none")))
        val taken = tree.toggle(AccessDraft(groups = listOf(2), servers = listOf("c")), 1)
        assertEquals(listOf(1L), taken.groups)
        assertTrue(taken.servers.isEmpty() && tree.state(taken, 2).inherited)
        val tagged = AccessDraft(tags = listOf(7))
        val part = tree.state(tagged, 1)
        assertEquals(FolderChoice(1, 4, whole = false, inherited = false, mixed = true), part)
        assertEquals(listOf("d"), tree.visible(tagged).map { it.id })
    }
}
