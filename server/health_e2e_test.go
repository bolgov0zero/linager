package server_test

import (
	"net/http"
	"testing"
)

// The section "Server": only for administrators; the limits are stored, checked and audited.
func TestServerHealth(t *testing.T) {
	base, db := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")

	var v struct {
		Level    string `json:"level"`
		Database struct {
			Size           int64 `json:"size"`
			Connections    int   `json:"connections"`
			MaxConnections int   `json:"max_connections"`
		} `json:"database"`
		Pools      []map[string]any `json:"pools"`
		Thresholds map[string]any   `json:"thresholds"`
		History    struct {
			Step int     `json:"step"`
			TS   []int64 `json:"ts"`
		} `json:"history"`
	}
	waitFor(t, "a sample", func() bool {
		return admin.do("GET", "/api/server/health?period=1h", nil, &v) == 200 && len(v.History.TS) > 0
	})
	if v.Database.Size <= 0 || v.Database.MaxConnections <= 0 || len(v.Pools) != 3 || v.History.Step != 30 {
		t.Fatalf("unexpected health: %+v", v)
	}
	bad := map[string]any{"disk_free": 90, "memory": 90, "cpu": 85, "cpu_minutes": 10, "pool_waits": 5}
	if c := admin.do("PUT", "/api/server/health/thresholds", bad, nil); c != http.StatusUnprocessableEntity {
		t.Fatalf("a limit out of range must be refused: %d", c)
	}
	good := map[string]any{"disk_free": 20, "memory": 80, "cpu": 70, "cpu_minutes": 5, "pool_waits": 3, "problems": true, "audit": false}
	if c := admin.do("PUT", "/api/server/health/thresholds", good, nil); c != 200 {
		t.Fatalf("store the limits: %d", c)
	}
	if c := admin.do("GET", "/api/server/health?period=24h", nil, &v); c != 200 || v.History.Step != 300 || v.Thresholds["disk_free"] != float64(20) {
		t.Fatalf("the stored limits and the day: %d %+v", c, v.Thresholds)
	}
	var n int
	if err := db.Pool.QueryRow(t.Context(), `SELECT count(*) FROM audit_log WHERE action='health.settings'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit: %d %v", n, err)
	}
	if c := admin.do("POST", "/api/users", map[string]any{"login": "oper", "password": "operator-long-password", "role": "operator"}, nil); c != 200 {
		t.Fatalf("create operator: %d", c)
	}
	oper := mustLogin(t, base, "oper", "operator-long-password")
	if c := oper.do("GET", "/api/server/health", nil, nil); c != http.StatusForbidden {
		t.Fatalf("an operator must not see the server: %d", c)
	}
}
