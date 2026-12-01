import Foundation
import Testing
@testable import LinagerKit

@Suite("The extra keyboard")
struct KeyboardTests {
    @Test func everyKeyOfTheCatalogHasAFaceAndNoneIsListedTwice() {
        let all = KeyboardCatalog.allKeys
        #expect(Set(all).count == all.count)
        for k in all { #expect(KeyboardCatalog.face(k) != nil, "\(k)") }
        #expect(KeyboardCatalog.face("nonsense") == nil)
    }

    @Test func facesAreWhatTheBarShows() {
        #expect(KeyboardCatalog.face("cc") == .word("^C"))
        #expect(KeyboardCatalog.face("cb") == .word("^B"))
        #expect(KeyboardCatalog.face("f10") == .word("F10"))
        #expect(KeyboardCatalog.face("~") == .mono("~"))
        #expect(KeyboardCatalog.face("left") == .icon("left"))
        #expect(KeyboardCatalog.face("paste") == .icon("paste"))
        #expect(KeyboardCatalog.face("ab") == .word("M-b"))
    }

    @Test func presetsAreFourKnownKeysWithUniqueIds() {
        let ids = KeyboardCatalog.presets.map(\.id)
        #expect(Set(ids).count == ids.count)
        for p in KeyboardCatalog.presets {
            #expect(KeyboardCatalog.isValid(p), "\(p.id)")
            #expect(p.keys.count == 4)
        }
        #expect(KeyboardCatalog.defaultSlots.allSatisfy(KeyboardCatalog.isPreset))
        // a preset id is a legal id of the server
        #expect(ids.allSatisfy { $0.range(of: "^[a-z0-9_-]{1,32}$", options: .regularExpression) != nil })
    }

    @Test func aBlockNeedsANameAndFourKeys() {
        #expect(KeyboardCatalog.isValid(KeyboardBlock(id: "u1", name: "Vim", keys: ["esc", ":", "/", "cc"])))
        #expect(!KeyboardCatalog.isValid(KeyboardBlock(id: "u1", name: "  ", keys: ["esc", ":", "/", "cc"])))
        #expect(!KeyboardCatalog.isValid(KeyboardBlock(id: "u1", name: "Vim", keys: ["esc", ":", "/"])))
        #expect(!KeyboardCatalog.isValid(KeyboardBlock(id: "u1", name: "Vim", keys: ["esc", ":", "/", "zzz"])))
        #expect(!KeyboardCatalog.isValid(KeyboardBlock(id: "u1", name: String(repeating: "x", count: 25), keys: ["esc", ":", "/", "cc"])))
    }

    @Test func aSetWithNothingChosenHasTheDefaultThreeOnTheBar() {
        let set = KeyboardDoc.empty.resolved()
        #expect(set.slots == ["ctl", "arr", "nav"])
        #expect(set.bar.map(\.id) == ["ctl", "arr", "nav"])
        #expect(set.presets.count == KeyboardCatalog.presets.count)
    }

    @Test func aDocumentOfTheEarlierBuildWithTwoPlacesGetsTheThird() {
        #expect(KeyboardDoc(blocks: [], slots: ["con", "arr"]).resolved().slots == ["con", "arr", "nav"])
        #expect(KeyboardDoc(blocks: [], slots: ["ctl", "nav"]).resolved().slots == ["ctl", "nav", "arr"])
    }

    @Test func aBlockOfThePersonCanStandOnTheBar() {
        let vim = KeyboardBlock(id: "u1", name: "Vim", keys: ["esc", ":", "/", "cc"])
        let set = KeyboardDoc(blocks: [vim], slots: ["u1", "nav", "con"]).resolved()
        #expect(set.bar == [vim, KeyboardCatalog.presets.first { $0.id == "nav" }!, KeyboardCatalog.presets.first { $0.id == "con" }!])
        #expect(set.slot(of: "u1") == 0)
        #expect(set.slot(of: "ctl") == nil)
    }

    @Test func aSlotThatNamesAMissingBlockFallsBackAndTheBarNeverHasTheSameBlockTwice() {
        // a block of a newer application, or one that was deleted on another phone
        #expect(KeyboardDoc(blocks: [], slots: ["gone", "arr", "nav"]).resolved().slots == ["ctl", "arr", "nav"])
        #expect(KeyboardDoc(blocks: [], slots: ["arr", "gone", "ctl"]).resolved().slots == ["arr", "ctl", "nav"])
        #expect(KeyboardDoc(blocks: [], slots: ["nav", "nav", "nav"]).resolved().slots == ["nav", "ctl", "arr"])
        #expect(KeyboardDoc(blocks: [], slots: ["x"]).resolved().slots == ["ctl", "arr", "nav"])
    }

    @Test func assigningABlockToAPlaceSwapsWithTheOtherPlace() {
        var doc = KeyboardDoc.empty
        doc.assign("con", to: 0)
        #expect(doc.slots == ["con", "arr", "nav"])
        doc.assign("arr", to: 0) // it stood on another place: they change places
        #expect(doc.slots == ["arr", "con", "nav"])
        doc.assign("nav", to: 1)
        #expect(doc.slots == ["arr", "nav", "con"])
        doc.assign("f14", to: 2)
        #expect(doc.slots == ["arr", "nav", "f14"])
        doc.assign("f14", to: 2) // the same again changes nothing
        #expect(doc.slots == ["arr", "nav", "f14"])
        doc.assign("ops", to: 3) // there is no fourth place
        #expect(doc.slots == ["arr", "nav", "f14"])
    }

    @Test func upsertAddsAndChangesAndTrimsTheName() {
        var doc = KeyboardDoc.empty
        doc.upsert(KeyboardBlock(id: "u1", name: " Vim ", keys: ["esc", ":", "/", "cc"]))
        #expect(doc.blocks.map(\.name) == ["Vim"])
        doc.upsert(KeyboardBlock(id: "u1", name: "Vi", keys: ["esc", ":", "/", "cd"]))
        #expect(doc.blocks.count == 1)
        #expect(doc.blocks[0].name == "Vi")
        #expect(doc.blocks[0].keys.last == "cd")
    }

    @Test func deletingABlockOnTheBarPutsAPresetInItsPlace() {
        var doc = KeyboardDoc(blocks: [KeyboardBlock(id: "u1", name: "Vim", keys: ["esc", ":", "/", "cc"])], slots: ["u1", "ctl", "nav"])
        doc.remove("u1")
        #expect(doc.blocks.isEmpty)
        let slots = doc.resolved().slots
        #expect(slots.count == 3 && Set(slots).count == 3)
        #expect(slots.allSatisfy(KeyboardCatalog.isPreset))
        #expect(slots[1] == "ctl" && slots[2] == "nav") // the others stay
        // a block that was not on the bar leaves the bar alone
        var other = KeyboardDoc(blocks: [KeyboardBlock(id: "u2", name: "A", keys: ["esc", ":", "/", "cc"])], slots: ["nav", "con", "ctl"])
        other.remove("u2")
        #expect(other.slots == ["nav", "con", "ctl"])
    }

    @Test func aNewIdIsFreeAndLegal() {
        let doc = KeyboardDoc(blocks: [KeyboardBlock(id: "u1", name: "A", keys: ["esc", ":", "/", "cc"])], slots: [])
        var calls = 0
        let id = KeyboardCatalog.newID(in: doc, random: { calls += 1; return calls == 1 ? 1 : 2 }) // "u1" is taken, the next one is free
        #expect(id == "u2")
        #expect(KeyboardCatalog.newID(in: doc).range(of: "^[a-z0-9_-]{1,32}$", options: .regularExpression) != nil)
    }

    @Test func theDocumentIsTheJSONOfTheServer() throws {
        let doc = KeyboardDoc(blocks: [KeyboardBlock(id: "u1", name: "Vim", keys: ["esc", ":", "/", "cc"])], slots: ["u1", "arr", "nav"])
        let data = try JSONEncoder().encode(doc)
        let obj = try #require(JSONSerialization.jsonObject(with: data) as? [String: Any])
        #expect(Set(obj.keys) == ["blocks", "slots"])
        #expect(try JSONDecoder().decode(KeyboardDoc.self, from: data) == doc)
        let fromServer = Data(#"{"blocks":[],"slots":[]}"#.utf8)
        #expect(try JSONDecoder().decode(KeyboardDoc.self, from: fromServer) == .empty)
    }
}
