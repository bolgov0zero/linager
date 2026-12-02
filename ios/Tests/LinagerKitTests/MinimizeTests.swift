import CoreGraphics
import Testing
@testable import LinagerKit

private final class Item: ShelvedConnection {
    let key: ConnectionKey
    init(_ type: ConnectionType, _ target: String, _ variant: String = "") { key = ConnectionKey(type, target: target, variant: variant) }
}

@Suite("Minimized connections")
struct ConnectionShelfTests {
    @Test("a request takes the connection of the same type and server, not another one")
    func sameTypeAndServer() {
        var shelf = ConnectionShelf<Item>()
        let term = Item(.terminal, "web-01"), rdp = Item(.rdp, "web-01")
        shelf.put(term)
        shelf.put(rdp)
        #expect(shelf.match(ConnectionKey(.terminal, target: "web-01")) === term)
        #expect(shelf.match(ConnectionKey(.rdp, target: "web-01")) === rdp)
        #expect(shelf.match(ConnectionKey(.assistant, target: "web-01")) == nil)
        #expect(shelf.match(ConnectionKey(.terminal, target: "web-02")) == nil)
    }

    @Test("an account that is asked for by name is not answered by another one")
    func account() {
        var shelf = ConnectionShelf<Item>()
        let root = Item(.terminal, "web-01", "root")
        shelf.put(root)
        #expect(shelf.match(ConnectionKey(.terminal, target: "web-01", variant: "deploy")) == nil)
        #expect(shelf.match(ConnectionKey(.terminal, target: "web-01", variant: "root")) === root)
        // a request with no account takes what there is
        #expect(shelf.match(ConnectionKey(.terminal, target: "web-01")) === root)
        let plain = Item(.terminal, "web-01")
        shelf.put(plain)
        shelf.put(root)
        #expect(shelf.match(ConnectionKey(.terminal, target: "web-01")) === plain)
    }

    @Test("the newest is the last, and putting one away again moves it there")
    func order() {
        var shelf = ConnectionShelf<Item>()
        let a = Item(.terminal, "a"), b = Item(.web, "1")
        shelf.put(a)
        shelf.put(b)
        shelf.put(a)
        #expect(shelf.count == 2)
        #expect(shelf.items.last === a)
        shelf.remove(a)
        #expect(shelf.items.count == 1 && shelf.items.first === b)
    }
}

@Suite("The drop of the swipe")
struct DropletTests {
    @Test("a drag to the right pulls nothing, a long one is slowed")
    func pull() {
        #expect(Droplet.pull(drag: 40) == 0)
        #expect(Droplet.pull(drag: -50) == 50)
        #expect(Droplet.pull(drag: -(Droplet.reach + 40)) == Droplet.reach + 10)
    }

    @Test("the neck tears far and joins again only nearer")
    func hysteresis() {
        #expect(!Droplet.isTorn(pull: Droplet.tear, was: false))
        #expect(Droplet.isTorn(pull: Droplet.tear + 1, was: false))
        #expect(Droplet.isTorn(pull: Droplet.rejoin + 1, was: true))
        #expect(!Droplet.isTorn(pull: Droplet.rejoin, was: true))
    }

    @Test("the colour goes from the colour of the button to full red")
    func heat() {
        #expect(Droplet.heat(pull: 0, torn: false) == 0)
        let mid = Droplet.heat(pull: 48, torn: false)
        #expect(mid > 0.2 && mid < 0.6)
        #expect(Droplet.heat(pull: Droplet.tear, torn: false) == 1)
        #expect(Droplet.heat(pull: 76, torn: true) == 1)
    }

    @Test("the drop grows to its size and the neck gets thinner")
    func shape() {
        #expect(Droplet.radius(pull: 0) == 0)
        #expect(Droplet.radius(pull: 80) == Droplet.dropRadius)
        #expect(Droplet.thickness(pull: 20) > Droplet.thickness(pull: 60))
        #expect(Droplet.thickness(pull: 60) > Droplet.thickness(pull: Droplet.tear))
    }

    @Test("there is no neck while the drop is inside the button; a stretched one starts on both circles")
    func neck() {
        #expect(Droplet.neck(x1: 100, r1: 26, x2: 101, r2: 22, thickness: 0.7) == nil)
        #expect(Droplet.neck(x1: 100, r1: 26, x2: 160, r2: 1, thickness: 0.7) == nil)
        let n = Droplet.neck(x1: 80, r1: 26, x2: 140, r2: 22, thickness: 0.4)
        #expect(n != nil)
        if let n {
            #expect(abs(((n.start.x - 80) * (n.start.x - 80) + n.start.y * n.start.y).squareRoot() - 26) < 0.01)
            #expect(abs(((n.end.x - 140) * (n.end.x - 140) + n.end.y * n.end.y).squareRoot() - 22) < 0.01)
            #expect(n.start.y > 0 && n.end.y > 0)
        }
    }
}

@Suite("Work in the background")
struct BackgroundWorkTests {
    @Test("the location runs only when allowed, wanted and needed")
    func holds() {
        #expect(holdsInBackground(access: .allowed, wanted: true, connections: 1))
        #expect(!holdsInBackground(access: .allowed, wanted: true, connections: 0))
        #expect(!holdsInBackground(access: .allowed, wanted: false, connections: 2))
        for access in [LocationAccess.notAsked, .denied, .servicesOff] {
            #expect(!holdsInBackground(access: access, wanted: true, connections: 2))
        }
    }

    @Test("the state the Settings show")
    func state() {
        #expect(BackgroundWorkState(access: .notAsked, wanted: true) == .notSet)
        #expect(BackgroundWorkState(access: .allowed, wanted: true) == .on)
        #expect(BackgroundWorkState(access: .allowed, wanted: false) == .off)
        #expect(BackgroundWorkState(access: .denied, wanted: true) == .denied)
        #expect(BackgroundWorkState(access: .servicesOff, wanted: false) == .servicesOff)
    }
}
