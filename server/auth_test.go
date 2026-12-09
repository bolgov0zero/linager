package server

import (
	"net/http"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func TestPasswordHashing(t *testing.T) {
	h, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword("correct horse battery", h) || VerifyPassword("wrong password!!", h) {
		t.Fatal("password verification failed")
	}
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("short passwords must be rejected")
	}
	if VerifyPassword("x", "garbage") {
		t.Fatal("malformed hash must not verify")
	}
}

func TestTOTPMatchAndStep(t *testing.T) {
	secret, _, err := NewTOTPSecret("admin")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	code, _ := totp.GenerateCode(secret, now)
	step, err := MatchTOTP(secret, code, now)
	if err != nil || step != now.Unix()/30 {
		t.Fatalf("step=%d err=%v", step, err)
	}
	if _, err := MatchTOTP(secret, "000000x", now); err == nil {
		t.Fatal("invalid code must fail")
	}
}

func TestLimiterAndLock(t *testing.T) {
	l := newLimiter(3, time.Minute)
	for i := 0; i < 3; i++ {
		if !l.Allow("a") {
			t.Fatal("should allow")
		}
	}
	if l.Allow("a") || !l.Allow("b") {
		t.Fatal("limiter misbehaves")
	}
	if lockDuration(4) != 0 || lockDuration(5) != time.Minute || lockDuration(50) != 15*time.Minute {
		t.Fatal("lockDuration wrong")
	}
}

func TestLoginNetIsTheSiteNotTheHost(t *testing.T) {
	for addr, want := range map[string]string{
		"203.0.113.77:5555":          "203.0.113.0/24",
		"203.0.113.5:1":              "203.0.113.0/24",
		"[2001:db8:1:2:3:4:5:6]:443": "2001:db8:1:2::/64",
		"[::ffff:198.51.100.9]:443":  "198.51.100.0/24",
		"garbage":                    "unknown",
	} {
		r := &http.Request{RemoteAddr: addr}
		if got := loginNet(r); got != want {
			t.Errorf("%s: %s, want %s", addr, got, want)
		}
	}
}
