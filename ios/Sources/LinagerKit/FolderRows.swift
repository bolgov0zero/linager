import Foundation

/// A row of a list that is laid out by the tree of folders: the head of a folder, or one record.
public enum FolderRow<Item>: Identifiable {
    /// `count`: the records inside, those of the folders under it included. `open`: its records are listed.
    case head(id: Int64, name: String, depth: Int, count: Int, open: Bool)
    /// The records that lie in no known folder get a head of their own with this id.
    case record(Item, id: String, depth: Int)

    public var id: String {
        switch self {
        case .head(let id, _, _, _, _): "f:\(id)"
        case .record(_, let id, _): "r:" + id
        }
    }
}

public enum FolderRows {
    /// The id of the head of the records that have no (known) folder.
    public static let looseId: Int64 = -1

    /// The records laid out by the tree: a folder, then its folders, then its own records; a folder with nothing inside (at any depth) is
    /// left out, and the records of a folder that is folded are not listed. `root` starts the tree from one folder (its head included); nil is the
    /// whole tree. The records that lie in no known folder come last, under a head of their own (shown only when the tree has folders).
    public static func build<Item>(items: [Item], folderOf: (Item) -> Int64?, idOf: (Item) -> String, folders: [Folder], root: Int64? = nil,
                                   collapsed: Set<Int64> = [], looseName: String = "") -> [FolderRow<Item>] {
        let known = Set(folders.map(\.id))
        var byFolder: [Int64: [Item]] = [:]
        var loose: [Item] = []
        for it in items {
            if let f = folderOf(it), known.contains(f) { byFolder[f, default: []].append(it) } else { loose.append(it) }
        }
        var children: [Int64?: [Folder]] = [:]
        for f in folders {
            let p = f.parentId.flatMap { known.contains($0) && $0 != f.id ? $0 : nil }
            children[p, default: []].append(f)
        }
        // the records under a folder at any depth
        var count: [Int64: Int] = [:]
        func total(_ id: Int64, _ seen: Set<Int64>) -> Int {
            if let c = count[id] { return c }
            var n = byFolder[id]?.count ?? 0
            for k in children[id] ?? [] where !seen.contains(k.id) { n += total(k.id, seen.union([k.id])) }
            count[id] = n
            return n
        }

        var out: [FolderRow<Item>] = []
        func walk(_ f: Folder, _ depth: Int, _ seen: Set<Int64>) {
            let n = total(f.id, seen.union([f.id]))
            guard n > 0 else { return }
            let open = !collapsed.contains(f.id)
            out.append(.head(id: f.id, name: f.name, depth: depth, count: n, open: open))
            guard open else { return }
            for k in children[f.id] ?? [] where !seen.contains(k.id) { walk(k, depth + 1, seen.union([f.id, k.id])) }
            for it in byFolder[f.id] ?? [] { out.append(.record(it, id: idOf(it), depth: depth)) }
        }

        if let root {
            if let f = folders.first(where: { $0.id == root }) { walk(f, 0, [f.id]) }
            return out
        }
        for f in children[nil] ?? [] { walk(f, 0, [f.id]) }
        if !loose.isEmpty {
            if folders.isEmpty {
                for it in loose { out.append(.record(it, id: idOf(it), depth: 0)) }
            } else {
                let open = !collapsed.contains(looseId)
                out.append(.head(id: looseId, name: looseName, depth: 0, count: loose.count, open: open))
                if open { for it in loose { out.append(.record(it, id: idOf(it), depth: 0)) } }
            }
        }
        return out
    }

    /// How many records lie in a folder and under it (the numbers of the tree of the menu). `nil` is the total.
    public static func count<Item>(items: [Item], folderOf: (Item) -> Int64?, folders: [Folder], in folder: Int64?) -> Int {
        guard let folder else { return items.count }
        let inside = Dashboard.subtree(folders, of: folder)
        return items.filter { folderOf($0).map(inside.contains) ?? false }.count
    }
}
