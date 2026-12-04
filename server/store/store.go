// Package store is the PostgreSQL access layer of the Linager server.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/bolgov0zero/linager/migrations"
)

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("not found")

// Store wraps a connection pool.
type Store struct {
	Pool *pgxpool.Pool
	// ensured remembers the partitions already created through this store and its siblings (per database: a wiped
	// test database must not be mistaken for one that still has them).
	ensured *sync.Map
	dsn     string
}

// PoolOptions shape one connection pool. The zero value keeps the defaults of pgx (and of the DSN).
type PoolOptions struct {
	// Name is the application_name of the connections, as pg_stat_activity shows it.
	Name string
	// Max and Min are the size of the pool; 0 keeps the default.
	Max, Min int32
	// AsyncCommit turns synchronous_commit off: a commit does not wait for the disk. A crash of the database may lose
	// the last fraction of a second of such writes (nothing is corrupted), so it is for data that comes again.
	AsyncCommit bool
}

func newPool(ctx context.Context, dsn string, o PoolOptions) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	if o.Name != "" {
		cfg.ConnConfig.RuntimeParams["application_name"] = o.Name
	}
	if o.AsyncCommit {
		cfg.ConnConfig.RuntimeParams["synchronous_commit"] = "off"
	}
	if o.Max > 0 {
		cfg.MaxConns = o.Max
		cfg.MinConns = min(o.Min, o.Max)
	}
	return pgxpool.NewWithConfig(ctx, cfg)
}

// Open connects to PostgreSQL and applies all pending migrations (forward only).
func Open(ctx context.Context, dsn string) (*Store, error) { return OpenWith(ctx, dsn, PoolOptions{}) }

// OpenWith is Open with a pool of the given shape.
func OpenWith(ctx context.Context, dsn string, o PoolOptions) (*Store, error) {
	pool, err := newPool(ctx, dsn, o)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database: %w", err)
	}
	s := &Store{Pool: pool, ensured: &sync.Map{}, dsn: dsn}
	if err := s.migrate(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrations: %w", err)
	}
	return s, nil
}

// Sibling is a store of the same database with a pool of its own, so that one kind of work cannot take the
// connections of another. It shares what the store remembers about the database and applies no migrations.
func (s *Store) Sibling(ctx context.Context, o PoolOptions) (*Store, error) {
	pool, err := newPool(ctx, s.dsn, o)
	if err != nil {
		return nil, err
	}
	return &Store{Pool: pool, ensured: s.ensured, dsn: s.dsn}, nil
}

// Close releases the pool.
func (s *Store) Close() { s.Pool.Close() }

func (s *Store) migrate(ctx context.Context) error {
	db := stdlib.OpenDBFromPool(s.Pool)
	defer func() { _ = db.Close() }()
	return migrateUp(ctx, db)
}

func migrateUp(ctx context.Context, db *sql.DB) error {
	goose.SetBaseFS(migrations.FS)
	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	// Serialize concurrent starters with an advisory lock.
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, "SELECT pg_advisory_lock(727274)"); err != nil {
		return err
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock(727274)") }()
	return goose.UpContext(ctx, db, ".")
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
