import Foundation
import Testing
@testable import LinagerKit

// The rules of "Role and access": the connection that is required, what is sent without the Devices section, and the tree.
struct AccessRulesTests {
    private let folders = [Folder(id: 1, name: "Office"), Folder(id: 2, name: "Books", parentId: 1), Folder(id: 3, name: "Racks", parentId: 1), Folder(id: 4, name: "Branch")]
    private let cards = [
        ServerCard(id: "a", name: "a", folderId: 2), ServerCard(id: "b", name: "b", folderId: 2), ServerCard(id: "c", name: "c", folderId: 1),
        ServerCard(id: "d", name: "d", folderId: 3, tags: [TagItem(id: 7, name: "prod", color: "red")]), ServerCard(id: "e", name: "e"),
    ]

    @Test func aWayToConnectAndTheSection() {
        var d = AccessDraft()
        #expect(d.needsConnection)
        d.modules = ["files", "disk"]
        #expect(d.needsConnection)
        d.modules.append("assistant_view")
        #expect(!d.needsConnection)
        d.devices = false
        d.quickSupport = true
        d.qsTags = [5]
        #expect(d.droppedModules == ["disk"])
        #expect(d.access.modules == ["files", "assistant_view", "quicksupport"])
        #expect(d.access.devices == false)
        #expect(AccessDraft(role: .auditor).access.devices == nil)
        #expect(!AccessDraft(role: .auditor).needsConnection)
    }

    @Test func theTreeIsFoldedAndAFolderCoversWhatIsUnderIt() {
        let tree = DeviceTree(folders: folders, cards: cards)
        #expect(tree.rows(open: [], query: "", looseName: "none").map(\.id) == ["f:1", "f:4", "f:-1"])
        #expect(tree.rows(open: [1], query: "", looseName: "none").map(\.id) == ["f:1", "f:2", "f:3", "c", "f:4", "f:-1"])
        #expect(tree.rows(open: [], query: "books", looseName: "none").map(\.id) == ["f:1", "f:2", "a", "b"])
        var d = AccessDraft()
        d.groups = [2]
        d.servers = ["c"]
        tree.toggle(&d, folder: 1)
        #expect(d.groups == [1] && d.servers.isEmpty)
        #expect(tree.state(d, folder: 2).inherited)
        var tagged = AccessDraft()
        tagged.tags = [7]
        let part = tree.state(tagged, folder: 1)
        #expect(part.visible == 1 && part.total == 4 && part.mixed && !part.whole)
        #expect(tree.visible(tagged).map(\.id) == ["d"])
    }
}
