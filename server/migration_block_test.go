package server_test

import (
	"context"
	"testing"
	"time"

	"github.com/bolgov0zero/linager/server/store"
)

// TestMigrationBlockOfAPendingChange: a change of the network or the firewall that waits for its confirmation keeps a device
// from moving; the row of a change whose time is over (the agent has rolled it back) does not.
func TestMigrationBlockOfAPendingChange(t *testing.T) {
	_, db := startAccountsServer(t)
	ctx := context.Background()
	var id string
	if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
		VALUES ('web','web','10.0.0.1','web'::bytea,'Debian','0.1.0',1) RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		left time.Duration
		want string
	}{{30 * time.Second, "pending_change"}, {-time.Minute, ""}} {
		if err := db.SetPending(ctx, id, store.Pending{Kind: "network", ChangeID: "c1", Deadline: time.Now().Add(c.left)}); err != nil {
			t.Fatal(err)
		}
		got, err := db.PendingMigrationBlock(ctx, id)
		if err != nil || got != c.want {
			t.Fatalf("a change with %v left: %q %v, want %q", c.left, got, err, c.want)
		}
	}
}
