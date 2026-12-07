package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/internal/config"
	"github.com/bolgov0zero/linager/server/store"
)

// CreateAdmin creates the first (and on this version only) administrator.
func CreateAdmin(ctx context.Context, db *store.Store, login, password string) error {
	login = strings.ToLower(strings.TrimSpace(login))
	if login == "" {
		return errors.New("login is required")
	}
	if n, err := db.UserCount(ctx); err != nil {
		return err
	} else if n > 0 {
		return errors.New("an administrator already exists")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	_, err = db.CreateAdmin(ctx, login, hash)
	return err
}

// ResetPassword sets a new password for an existing user, clears the lock-out and signs the user out everywhere.
// It is the way back when the administrator has lost the password: `linager server reset-password` on the server.
func ResetPassword(ctx context.Context, db *store.Store, login, password string) error {
	login = strings.ToLower(strings.TrimSpace(login))
	u, err := db.UserByLogin(ctx, login)
	if err != nil {
		return fmt.Errorf("user %q: %w", login, err)
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	if err := db.SetPassword(ctx, u.ID, hash); err != nil {
		return err
	}
	if err := db.RecordLoginSuccess(ctx, u.ID); err != nil {
		return err
	}
	if _, err := db.Pool.Exec(ctx, `DELETE FROM sessions WHERE user_id=$1`, u.ID); err != nil {
		return err
	}
	_ = db.WriteAudit(ctx, store.Audit{Actor: "cli", Action: "user.password_reset", TargetType: "user", TargetName: login, Result: "ok"})
	return nil
}

// Run starts the agent and application listeners and blocks until ctx is cancelled.
func Run(ctx context.Context, cfg *config.Server, log *slog.Logger) error {
	db, err := store.OpenWith(ctx, cfg.Database.DSN, adminPool)
	if err != nil {
		return err
	}
	defer db.Close()
	agentDB, err := db.Sibling(ctx, agentsPool)
	if err != nil {
		return err
	}
	defer agentDB.Close()
	maintDB, err := db.Sibling(ctx, maintenancePool)
	if err != nil {
		return err
	}
	defer maintDB.Close()
	go watchPools(ctx, log, map[string]*store.Store{"admin": db, "agents": agentDB, "maintenance": maintDB})
	if err := db.QSCloseStale(ctx); err != nil { // what the stop before this start left open in the logs of Quick Support
		log.Warn("close the logs of Quick Support", "err", err)
	}
	fixed, err := SecureKeyFiles(cfg.DataDir)
	if err != nil {
		return err
	}
	for _, p := range fixed {
		log.Warn("a private key had open permissions and was set to 0600 (was it restored from a backup?)", "file", p)
	}
	for _, p := range cfg.Tightened {
		log.Warn("the configuration file had open permissions and was set to 0600", "file", p)
	}
	keys, err := LoadKeys(cfg.DataDir)
	if err != nil {
		return err
	}
	hub := NewHub()
	live := NewLive()
	metrics := NewMetrics(agentDB, live, log)
	metrics.Read = db
	updates, err := NewUpdates(db, hub, cfg, log)
	if err != nil {
		return err
	}
	updates.AgentDB = agentDB
	hub.OnChange = func(id string, online bool) {
		go metrics.Status(ctx, id, online)
		go updates.AgentOnline(ctx, id, online)
	}
	go updates.Run(ctx)
	admin, err := NewAdmin(db, keys, hub, live, metrics, updates, cfg, log)
	if err != nil {
		return err
	}
	go admin.SSH.Run(ctx)
	go admin.RunJoinPurge(ctx)
	go admin.RunWebChecks(ctx)
	agents := NewAgentPort(db, keys, hub, metrics, updates, log)
	agents.AgentDB = agentDB
	agents.CertLifetime = cfg.AgentCertLifetime()
	agents.Live = live
	conn, err := NewConnection(ctx, cfg, db, hub, agents, keys, log)
	if err != nil {
		return err
	}
	conn.agentDB = agentDB
	agents.Conn = conn
	admin.Conn = conn
	conn.ssh = admin.SSH
	admin.SSH.SetPort(strconv.Itoa(conn.State().AgentPort)) // the port the panel stored wins over server.yaml
	disk := databaseDisk(ctx, maintDB, cfg.DataDir)
	admin.Disk = disk
	go (&Scheduler{DB: maintDB, Log: log, Disk: disk, Pause: metrics.Pause}).Run(ctx)
	go admin.Access.Run(ctx)
	go admin.Health.Run(ctx, map[string]*store.Store{"admin": db, "agents": agentDB, "maintenance": maintDB}, disk, metrics.Paused)

	// the API is served on the application port (and nowhere else): the interface is the desktop application
	errc := make(chan error, 4)
	if err := conn.Start(errc, admin.Handler()); err != nil {
		return err
	}
	if cfg.Admin.Listen != "" {
		serveLegacyHealth(ctx, cfg.Admin.Listen, log)
	}
	go func() {
		t := time.NewTicker(10 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := maintDB.PurgeExpired(ctx); err != nil {
					log.Warn("purge expired", "err", err)
				}
			}
		}
	}()
	st := conn.State()
	log.Info("linager server started", "agents", cfg.Agents.Listen, "agent_port", st.AgentPort, "app_port", st.AppPort, "move_from", st.LegacyPort)

	select {
	case <-ctx.Done():
	case err = <-errc:
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn.Shutdown(shutdown)
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	return err
}
