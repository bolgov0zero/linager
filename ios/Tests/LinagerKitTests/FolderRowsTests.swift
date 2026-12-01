import Foundation
import Testing
@testable import LinagerKit

@Suite("Folder rows")
struct FolderRowsTests {
    private struct Rec { let id: String; let folder: Int64? }

    private let folders = [Folder(id: 1, name: "Production"), Folder(id: 2, name: "Web", parentId: 1), Folder(id: 3, name: "DB", parentId: 1),
                           Folder(id: 4, name: "Staging"), Folder(id: 5, name: "Empty")]

    private func rows(_ items: [Rec], root: Int64? = nil, collapsed: Set<Int64> = []) -> [String] {
        FolderRows.build(items: items, folderOf: { $0.folder }, idOf: { $0.id }, folders: folders, root: root, collapsed: collapsed, looseName: "None").map {
            switch $0 {
            case .head(let id, let name, let depth, let count, let open): "\(String(repeating: "-", count: depth))\(name)#\(id)(\(count))\(open ? "" : "x")"
            case .record(_, let id, let depth): "\(String(repeating: "-", count: depth + 1))\(id)"
            }
        }
    }

    @Test func aFolderIsFollowedByItsRecordsAndThenItsFolders() {
        let items = [Rec(id: "w1", folder: 2), Rec(id: "d1", folder: 3), Rec(id: "s1", folder: 4), Rec(id: "p1", folder: 1)]
        #expect(rows(items) == ["Production#1(3)", "-p1", "-Web#2(1)", "--w1", "-DB#3(1)", "--d1", "Staging#4(1)", "-s1"])
    }

    @Test func aFolderWithNothingInsideIsLeftOut() {
        #expect(rows([Rec(id: "s1", folder: 4)]) == ["Staging#4(1)", "-s1"])
    }

    @Test func aFoldedFolderListsNoRecordsButTheNumberStays() {
        let items = [Rec(id: "w1", folder: 2), Rec(id: "d1", folder: 3)]
        #expect(rows(items, collapsed: [1]) == ["Production#1(2)x"])
        #expect(rows(items, collapsed: [2]) == ["Production#1(2)", "-Web#2(1)x", "-DB#3(1)", "--d1"])
    }

    @Test func aChosenFolderStartsTheTreeFromItself() {
        let items = [Rec(id: "w1", folder: 2), Rec(id: "d1", folder: 3), Rec(id: "s1", folder: 4)]
        #expect(rows(items, root: 1) == ["Production#1(2)", "-Web#2(1)", "--w1", "-DB#3(1)", "--d1"])
        #expect(rows(items, root: 2) == ["Web#2(1)", "-w1"])
        #expect(rows(items, root: 5).isEmpty)
    }

    @Test func recordsWithoutAKnownFolderComeLastUnderAHeadOfTheirOwn() {
        let items = [Rec(id: "s1", folder: 4), Rec(id: "x", folder: nil), Rec(id: "y", folder: 99)]
        #expect(rows(items) == ["Staging#4(1)", "-s1", "None#-1(2)", "-x", "-y"])
        #expect(rows(items, collapsed: [FolderRows.looseId]) == ["Staging#4(1)", "-s1", "None#-1(2)x"])
    }

    @Test func withoutFoldersTheRecordsAreAPlainList() {
        let list = FolderRows.build(items: [Rec(id: "a", folder: nil)], folderOf: { $0.folder }, idOf: { $0.id }, folders: [])
        #expect(list.count == 1)
        if case .record(_, let id, let depth) = list[0] { #expect(id == "a" && depth == 0) } else { Issue.record("a record was expected") }
    }

    @Test func aBrokenTreeDoesNotLoopForever() {
        let loop = [Folder(id: 1, name: "A", parentId: 2), Folder(id: 2, name: "B", parentId: 1), Folder(id: 3, name: "Self", parentId: 3)]
        let list = FolderRows.build(items: [Rec(id: "a", folder: 1), Rec(id: "c", folder: 3)], folderOf: { $0.folder }, idOf: { $0.id }, folders: loop)
        #expect(list.count >= 1)
    }

    @Test func theNumbersOfTheTreeOfTheMenu() {
        let items = [Rec(id: "w1", folder: 2), Rec(id: "d1", folder: 3), Rec(id: "s1", folder: 4)]
        #expect(FolderRows.count(items: items, folderOf: { $0.folder }, folders: folders, in: nil) == 3)
        #expect(FolderRows.count(items: items, folderOf: { $0.folder }, folders: folders, in: 1) == 2)
        #expect(FolderRows.count(items: items, folderOf: { $0.folder }, folders: folders, in: 5) == 0)
    }
}
