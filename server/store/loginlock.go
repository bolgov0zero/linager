package store

import (
	"context"
	"time"
)

// LoginAttackFails is how many failed sign-ins for one login, from everywhere together, within LoginAttackWindow make it "under
// attack": from then on only a device the user is known by may try the login (see LoginBlocked).
const (
	LoginAttackFails  = 20
	LoginAttackWindow = 15 * time.Minute
	loginKeep         = time.Hour // an idle row, and the count of failures in a row, are forgotten after this
	maxLoginKey       = 128
)

func loginKey(s string) string {
	if len(s) > maxLoginKey {
		return s[:maxLoginKey]
	}
	return s
}

// LoginBlocked tells whether a sign-in of the login from the network must be refused before the password is looked at: pair is the lock
// of this login from this network, attack that many attempts fail for the login from everywhere. A caller that knows the device (see
// KnownDevice) does not ask.
func (s *Store) LoginBlocked(ctx context.Context, login, net string) (pair, attack bool, err error) {
	login = loginKey(login)
	var failed int
	err = s.Pool.QueryRow(ctx, `SELECT
		coalesce((SELECT locked_until > now() FROM login_failures WHERE login=$1 AND net=$2), false),
		coalesce((SELECT sum(failed) FROM login_failures WHERE login=$1 AND last_at > now() - make_interval(secs => $3)), 0)`,
		login, net, LoginAttackWindow.Seconds()).Scan(&pair, &failed)
	return pair, failed >= LoginAttackFails, err
}

// RecordLoginFail counts a failed sign-in of the login from the network and locks that pair when lock(n) says so for n failures in a
// row (the count starts again after an hour without failures).
func (s *Store) RecordLoginFail(ctx context.Context, login, net string, lock func(n int) time.Duration) error {
	login = loginKey(login)
	var n int
	err := s.Pool.QueryRow(ctx, `INSERT INTO login_failures (login, net, failed) VALUES ($1,$2,1)
		ON CONFLICT (login, net) DO UPDATE SET
			failed = CASE WHEN login_failures.last_at < now() - make_interval(secs => $3) THEN 1 ELSE login_failures.failed + 1 END,
			last_at = now(),
			locked_until = CASE WHEN login_failures.last_at < now() - make_interval(secs => $3) THEN NULL ELSE login_failures.locked_until END
		RETURNING failed`, login, net, loginKeep.Seconds()).Scan(&n)
	if err != nil {
		return err
	}
	if d := lock(n); d > 0 {
		if _, err := s.Pool.Exec(ctx, `UPDATE login_failures SET locked_until = now() + make_interval(secs => $3) WHERE login=$1 AND net=$2`, login, net, d.Seconds()); err != nil {
			return err
		}
	}
	// old rows go as new failures come, so the table does not grow with the logins somebody tries
	_, err = s.Pool.Exec(ctx, `DELETE FROM login_failures WHERE last_at < now() - make_interval(secs => $1)`, loginKeep.Seconds())
	return err
}

// ClearLoginPair forgets the failures of the login from the network: it signed in.
func (s *Store) ClearLoginPair(ctx context.Context, login, net string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM login_failures WHERE login=$1 AND net=$2`, loginKey(login), net)
	return err
}

// ClearLoginAll lifts every lock of the login, from every network (a password was reset).
func (s *Store) ClearLoginAll(ctx context.Context, login string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM login_failures WHERE login=$1`, loginKey(login))
	return err
}

// KnownDevice tells whether the token is of a device of the user that stays approved: it signed in before, and only the one that has
// the token can show it. Such a device is not stopped by a lock someone else brought on.
func (s *Store) KnownDevice(ctx context.Context, userID int64, tokenHash []byte) (bool, error) {
	var ok bool
	err := s.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM devices WHERE user_id=$1 AND token_hash=$2 AND status='approved')`, userID, tokenHash).Scan(&ok)
	return ok, err
}
