package server

import (
	"slices"
	"testing"

	"github.com/bolgov0zero/linager/internal/assist"
)

func TestAssistantPlacesInASession(t *testing.T) {
	a := &Admin{}
	one := a.assistJoin("srv", "console", "anna", 2)
	two := a.assistJoin("srv", "console", "boris", 2)
	if one == nil || two == nil {
		t.Fatal("two places were asked for two")
	}
	if a.assistJoin("srv", "console", "clara", 2) != nil {
		t.Fatal("the third one must be refused")
	}
	// the other session of the same computer and the same session of another computer have places of their own
	if a.assistJoin("srv", "2", "clara", 1) == nil || a.assistJoin("other", "console", "clara", 1) == nil {
		t.Fatal("places are per computer and session")
	}
	if got := a.assistOthers("srv", "console", one); !slices.Equal(got, []string{"boris"}) {
		t.Fatalf("others of anna: %v", got)
	}
	// both were told about the arrival of the second one
	select {
	case <-one.nudge:
	default:
		t.Fatal("the first one must be nudged")
	}
	<-two.nudge // its own arrival
	a.assistLeave("srv", "console", two)
	select {
	case <-one.nudge:
	default:
		t.Fatal("the first one must be nudged when the second leaves")
	}
	if got := a.assistOthers("srv", "console", one); len(got) != 0 {
		t.Fatalf("alone again: %v", got)
	}
	if a.assistJoin("srv", "console", "clara", 2) == nil {
		t.Fatal("the place is free again")
	}
	a.assistLeave("srv", "console", one)
	a.assistLeave("srv", "console", one) // twice does no harm
}

func TestAssistantSettingsSessions(t *testing.T) {
	s := assist.DefaultSettings()
	if s.Limit() != 1 || s.Validate() != nil {
		t.Fatalf("the default is one operator: %d %v", s.Limit(), s.Validate())
	}
	for n, ok := range map[int]bool{-1: false, 0: true, 1: true, 4: true, 5: false} {
		s.Sessions = n
		if (s.Validate() == nil) != ok {
			t.Errorf("sessions %d: %v", n, s.Validate())
		}
	}
	s.Sessions = 3
	if s.Limit() != 3 {
		t.Fatalf("limit: %d", s.Limit())
	}
}
