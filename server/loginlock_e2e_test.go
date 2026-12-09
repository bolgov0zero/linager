package server_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

// Failed sign-ins lock the pair "login and network", not the account: a stranger who keeps a wrong password going cannot shut the
// owner out, because the owner's device is known; a login that does not exist is locked the same way, so the answer reveals nothing.
func TestFailedSigninsDoNotLockTheOwnerOut(t *testing.T) {
	base, db := startAccountsServer(t)
	owner := deviceClient(t, base, token('o'), "desktop", "Mac")
	if code, _ := owner.login("admin", "a-long-test-password", nil); code != 200 {
		t.Fatalf("the owner signs in: %d", code) // the device is known from now on
	}

	stranger := newClient(t, base)
	var last int
	for i := 0; i < 6; i++ {
		last, _ = stranger.login("admin", "wrong-password-here", nil)
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("the stranger is locked after five failures, got %d", last)
	}
	if code, _ := stranger.login("admin", "a-long-test-password", nil); code != http.StatusTooManyRequests {
		t.Fatalf("a stranger, even with the right password, waits: %d", code)
	}

	// another device the user is not known by gets no help from a token it made up
	if code, _ := deviceClient(t, base, token('x'), "desktop", "Mac").login("admin", "a-long-test-password", nil); code != http.StatusTooManyRequests {
		t.Fatalf("an unknown device: %d", code)
	}

	// the owner's device passes, with the right password (and the success clears the failures of this network)
	again := deviceClient(t, base, token('o'), "desktop", "Mac")
	if code, _ := again.login("admin", "a-long-test-password", nil); code != 200 {
		t.Fatalf("the known device must not be locked out: %d", code)
	}
	// but its wrong password is still wrong
	if code, _ := deviceClient(t, base, token('o'), "desktop", "Mac").login("admin", "wrong-password-here", nil); code != http.StatusUnauthorized {
		t.Fatalf("a wrong password from a known device: %d", code)
	}

	// a login that does not exist is locked after five failures too: the answers are the same
	ghost := newClient(t, base)
	var codes []int
	for i := 0; i < 6; i++ {
		c, _ := ghost.login("nobody-here", "wrong-password-here", nil)
		codes = append(codes, c)
	}
	want := []int{401, 401, 401, 401, 401, 429}
	for i := range want {
		if codes[i] != want[i] {
			t.Fatalf("a login that does not exist: %v, want %v", codes, want)
		}
	}

	// many failures from everywhere (a spread attack): a stranger on a fresh network is stopped at once, the known device is not
	for i := 0; i < 25; i++ {
		if err := db.RecordLoginFail(t.Context(), "admin", fmt.Sprintf("10.9.%d.0/24", i), func(int) time.Duration { return 0 }); err != nil {
			t.Fatal(err)
		}
	}
	if pair, attack, err := db.LoginBlocked(t.Context(), "admin", "192.0.2.0/24"); err != nil || pair || !attack {
		t.Fatalf("under attack: pair=%v attack=%v err=%v", pair, attack, err)
	}
	if code, _ := deviceClient(t, base, token('o'), "desktop", "Mac").login("admin", "a-long-test-password", nil); code != 200 {
		t.Fatalf("the known device while the login is under attack: %d", code)
	}
	if err := db.ClearLoginAll(t.Context(), "admin"); err != nil {
		t.Fatal(err)
	}
	if pair, attack, _ := db.LoginBlocked(t.Context(), "admin", "127.0.0.0/24"); pair || attack {
		t.Fatal("ClearLoginAll must lift everything")
	}
}
