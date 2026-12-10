import Foundation

// The rules of "Role and access" (the same as app/frontend/src/lib/settings/access-model.ts): the steps of a role, what an operator
// can be given with and without the Devices section, and which devices a draft shows. No screen and no calls.

public enum AccessStep: String, Sendable, CaseIterable, Hashable {
    case user, sections, devices, modules, web, quickSupport, review

    public static func flow(_ role: UserRole) -> [AccessStep] {
        switch role {
        case .admin: [.user]
        case .operator: [.user, .sections, .devices, .modules, .web, .quickSupport, .review]
        case .auditor: [.user, .devices, .review]
        }
    }
}

/// What the screens hold while a user is made or changed. `modules` are the modules of a device; Quick Support is a switch of its own.
public struct AccessDraft: Equatable, Sendable {
    public var role: UserRole
    public var devices: Bool
    public var servers: [String]
    public var groups: [Int64]
    public var tags: [Int64]
    public var modules: [String]
    public var web: [Int64]
    public var quickSupport: Bool
    public var qsTags: [Int64]

    public init(role: UserRole = .operator, access: UserAccess? = nil) {
        self.role = role
        devices = access?.devices ?? true
        servers = access?.servers ?? []
        groups = access?.groups ?? []
        tags = access?.tags ?? []
        modules = access?.agentModules ?? []
        web = access?.web ?? []
        quickSupport = access?.quickSupport ?? false
        qsTags = access?.qsTags ?? []
    }

    /// The modules that are saved: without the Devices section the ones of the page of a device are taken off.
    public var effectiveModules: [String] {
        guard role == .operator else { return [] }
        return devices ? modules : modules.filter { AdminModules.console.contains($0) }
    }

    public var droppedModules: [String] { devices ? [] : modules.filter { !AdminModules.console.contains($0) } }

    /// An operator without a way to connect cannot be saved.
    public var needsConnection: Bool { role == .operator && !modules.contains { AdminModules.connect.contains($0) } }

    /// What is sent to the server.
    public var access: UserAccess {
        switch role {
        case .admin: UserAccess()
        case .auditor: UserAccess(servers: servers, groups: groups, tags: tags)
        case .operator:
            UserAccess(servers: servers, groups: groups, tags: tags,
                       modules: effectiveModules + (quickSupport ? [UserAccess.quickSupportModule] : []),
                       web: web, qsTags: quickSupport ? qsTags : [], devices: devices)
        }
    }
}

/// Why a device is visible: through a folder, through a tag, or by itself.
public enum DeviceVisibility: Equatable, Sendable {
    case folder
    case tag(Int64)
    case own
}

public struct FolderChoice: Equatable, Sendable {
    /// How many devices under the folder are visible, and how many there are.
    public let visible: Int
    public let total: Int
    /// The whole folder is given: itself, from a folder above, or (outside any folder) every device of it.
    public let whole: Bool
    /// Given from a folder above: it cannot be switched here.
    public let inherited: Bool
    /// Something inside is given, not the whole.
    public let mixed: Bool
}

public enum DeviceTreeRow: Identifiable, Sendable {
    case folder(id: Int64, name: String, depth: Int, open: Bool)
    case device(ServerCard, depth: Int)

    public var id: String {
        switch self {
        case .folder(let id, _, _, _): "f:\(id)"
        case .device(let c, _): c.id
        }
    }
}

/// The tree of the folders with their devices, for the choice of what a person sees. The devices outside any folder stand under
/// `FolderRows.looseId`.
public struct DeviceTree {
    private let folders: [Folder]
    private let cards: [ServerCard]
    private let known: Set<Int64>
    private let children: [Int64?: [Folder]]

    public init(folders: [Folder], cards: [ServerCard]) {
        self.folders = folders
        self.cards = cards.sorted { $0.name.localizedStandardCompare($1.name) == .orderedAscending }
        let ids = Set(folders.map(\.id))
        known = ids
        children = Dictionary(grouping: folders) { f in f.parentId.flatMap { ids.contains($0) && $0 != f.id ? $0 : nil } }
    }

    /// The folder and every folder under it.
    public func subtree(_ id: Int64) -> Set<Int64> {
        var out: Set<Int64> = [id]
        var grew = true
        while grew {
            grew = false
            for f in folders where !out.contains(f.id) && f.parentId.map(out.contains) == true {
                out.insert(f.id)
                grew = true
            }
        }
        return out
    }

    private func covered(_ d: AccessDraft) -> Set<Int64> { d.groups.reduce(into: []) { $0.formUnion(subtree($1)) } }

    private func isLoose(_ c: ServerCard) -> Bool { c.folderId.map { !known.contains($0) } ?? true }

    private func under(_ id: Int64) -> [ServerCard] {
        if id == FolderRows.looseId { return cards.filter(isLoose) }
        let ids = subtree(id)
        return cards.filter { c in c.folderId.map(ids.contains) == true }
    }

    private func why(_ d: AccessDraft, _ covered: Set<Int64>, _ c: ServerCard) -> DeviceVisibility? {
        if let f = c.folderId, covered.contains(f) { return .folder }
        if let t = c.tags.first(where: { d.tags.contains($0.id) }) { return .tag(t.id) }
        return d.servers.contains(c.id) ? .own : nil
    }

    public func why(_ d: AccessDraft, _ c: ServerCard) -> DeviceVisibility? { why(d, covered(d), c) }

    public func visible(_ d: AccessDraft) -> [ServerCard] {
        let cov = covered(d)
        return cards.filter { why(d, cov, $0) != nil }
    }

    /// The rows, folded unless the folder is in `open`: the subfolders first, then the devices by name, the devices outside any folder
    /// last. A search opens what has a match.
    public func rows(open: Set<Int64>, query: String, looseName: String) -> [DeviceTreeRow] {
        let q = query.trimmingCharacters(in: .whitespaces)
        func hit(_ c: ServerCard) -> Bool { q.isEmpty || c.name.localizedCaseInsensitiveContains(q) || c.address.localizedCaseInsensitiveContains(q) }
        func named(_ f: Folder) -> Bool { !q.isEmpty && f.name.localizedCaseInsensitiveContains(q) }
        func matches(_ f: Folder, _ seen: Set<Int64>) -> Bool {
            q.isEmpty || named(f) || under(f.id).contains(where: hit)
                || (children[f.id] ?? []).contains { !seen.contains($0.id) && matches($0, seen.union([f.id])) }
        }
        var out: [DeviceTreeRow] = []
        func walk(_ f: Folder, _ depth: Int, _ above: Bool, _ seen: Set<Int64>) {
            if !above && !matches(f, seen) { return }
            let all = above || named(f)
            let shown = !q.isEmpty || open.contains(f.id)
            out.append(.folder(id: f.id, name: f.name, depth: depth, open: shown))
            guard shown else { return }
            for k in children[f.id] ?? [] where !seen.contains(k.id) { walk(k, depth + 1, all, seen.union([f.id])) }
            for c in cards where c.folderId == f.id && (all || hit(c)) { out.append(.device(c, depth: depth + 1)) }
        }
        for f in children[nil] ?? [] { walk(f, 0, false, [f.id]) }
        let loose = cards.filter { isLoose($0) && hit($0) }
        if !loose.isEmpty {
            let shown = !q.isEmpty || open.contains(FolderRows.looseId)
            out.append(.folder(id: FolderRows.looseId, name: looseName, depth: 0, open: shown))
            if shown { for c in loose { out.append(.device(c, depth: 1)) } }
        }
        return out
    }

    public func state(_ d: AccessDraft, folder id: Int64) -> FolderChoice {
        let all = under(id)
        let cov = covered(d)
        let seen = all.filter { why(d, cov, $0) != nil }.count
        if id == FolderRows.looseId {
            let whole = !all.isEmpty && all.allSatisfy { d.servers.contains($0.id) }
            return FolderChoice(visible: seen, total: all.count, whole: whole, inherited: false, mixed: !whole && seen > 0)
        }
        let own = d.groups.contains(id)
        let inherited = !own && cov.contains(id)
        let whole = own || inherited
        let inner = subtree(id)
        return FolderChoice(visible: seen, total: all.count, whole: whole, inherited: inherited, mixed: !whole && (seen > 0 || d.groups.contains(where: inner.contains)))
    }

    /// Gives or takes away a folder. A folder that is given covers what is under it, so the single choices there are dropped.
    public func toggle(_ d: inout AccessDraft, folder id: Int64) {
        let inside = Set(under(id).map(\.id))
        if id == FolderRows.looseId {
            let all = inside.allSatisfy(d.servers.contains)
            d.servers.removeAll(where: inside.contains)
            if !all { d.servers.append(contentsOf: under(id).map(\.id)) }
            return
        }
        if d.groups.contains(id) { d.groups.removeAll { $0 == id }; return }
        if covered(d).contains(id) { return }
        let inner = subtree(id)
        d.groups.removeAll(where: inner.contains)
        d.groups.append(id)
        d.servers.removeAll(where: inside.contains)
    }
}
