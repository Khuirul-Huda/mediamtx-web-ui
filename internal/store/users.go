package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Role is a user's permission level.
type Role string

const (
	// RoleAdmin may manage users, channels and settings.
	RoleAdmin Role = "admin"
	// RoleOperator may manage channels.
	RoleOperator Role = "operator"
	// RoleViewer may only view channels.
	RoleViewer Role = "viewer"
)

// Valid reports whether r is one of the known roles.
func (r Role) Valid() bool {
	switch r {
	case RoleAdmin, RoleOperator, RoleViewer:
		return true
	}
	return false
}

// User is a stored account.
type User struct {
	ID           int64
	Name         string
	Role         Role
	CredentialID []byte // 32 random bytes, OPAQUE credential identifier
	Record       []byte // serialized OPAQUE registration record; nil until enrolled
	Disabled     bool
	FailedLogins int
	LockedUntil  time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewUser holds the fields needed to create a user.
type NewUser struct {
	Name         string
	Role         Role
	CredentialID []byte
}

const userColumns = `id, name, role, credential_id, record, disabled, failed_logins, locked_until, created_at, updated_at`

const (
	insertUserSQL = `INSERT INTO users (name, role, credential_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?) RETURNING ` + userColumns
	selectUserByIDSQL    = `SELECT ` + userColumns + ` FROM users WHERE id = ?`
	selectUserByNameSQL  = `SELECT ` + userColumns + ` FROM users WHERE name = ?`
	selectUsersSQL       = `SELECT ` + userColumns + ` FROM users ORDER BY name, id`
	countActiveAdminsSQL = `SELECT COUNT(*) FROM users
		WHERE role = 'admin' AND disabled = 0 AND record IS NOT NULL`
	setUserRoleSQL    = `UPDATE users SET role = ?, updated_at = ? WHERE id = ?`
	setDisabledSQL    = `UPDATE users SET disabled = ?, updated_at = ? WHERE id = ?`
	setUserRecordSQL  = `UPDATE users SET record = ?, failed_logins = 0, locked_until = NULL, updated_at = ? WHERE id = ?`
	deleteUserSQL     = `DELETE FROM users WHERE id = ?`
	addFailedLoginSQL = `UPDATE users SET failed_logins = failed_logins + 1 WHERE id = ? RETURNING failed_logins`
	resetFailedSQL    = `UPDATE users SET failed_logins = 0, locked_until = NULL WHERE id = ?`
	lockUserSQL       = `UPDATE users SET locked_until = ? WHERE id = ?`
)

// CreateUser inserts a user. It returns ErrConflict when the name (ignoring case) is taken.
func (s *Store) CreateUser(ctx context.Context, u NewUser) (User, error) {
	if !u.Role.Valid() {
		return User{}, fmt.Errorf("creating user: invalid role %q", u.Role)
	}
	now := toMillis(time.Now())
	row := s.db.QueryRowContext(ctx, insertUserSQL, u.Name, string(u.Role), u.CredentialID, now, now)
	created, err := scanUser(row)
	if err != nil {
		return User{}, fmt.Errorf("creating user: %w", mapUnique(err))
	}
	return created, nil
}

// UserByID returns the user with the given id, or ErrNotFound.
func (s *Store) UserByID(ctx context.Context, id int64) (User, error) {
	return s.queryUser(ctx, selectUserByIDSQL, id)
}

// UserByName returns the user with the given name (ignoring case), or ErrNotFound.
func (s *Store) UserByName(ctx context.Context, name string) (User, error) {
	return s.queryUser(ctx, selectUserByNameSQL, name)
}

// ListUsers returns all users ordered by name.
func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, selectUsersSQL)
	if err != nil {
		return nil, fmt.Errorf("listing users: %w", err)
	}
	return collectRows(rows, scanUser)
}

// CountActiveAdmins counts admins that are enabled and have a registration record.
func (s *Store) CountActiveAdmins(ctx context.Context) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, countActiveAdminsSQL).Scan(&n); err != nil {
		return 0, fmt.Errorf("counting admins: %w", err)
	}
	return n, nil
}

// SetUserRole changes a user's role, or returns ErrNotFound.
func (s *Store) SetUserRole(ctx context.Context, id int64, role Role) error {
	if !role.Valid() {
		return fmt.Errorf("setting role: invalid role %q", role)
	}
	if err := s.execOne(ctx, setUserRoleSQL, string(role), toMillis(time.Now()), id); err != nil {
		return fmt.Errorf("setting role: %w", err)
	}
	return nil
}

// DisableUser blocks a user from signing in, or returns ErrNotFound.
func (s *Store) DisableUser(ctx context.Context, id int64) error {
	return s.setDisabled(ctx, id, true)
}

// EnableUser allows a disabled user to sign in again, or returns ErrNotFound.
func (s *Store) EnableUser(ctx context.Context, id int64) error {
	return s.setDisabled(ctx, id, false)
}

func (s *Store) setDisabled(ctx context.Context, id int64, disabled bool) error {
	if err := s.execOne(ctx, setDisabledSQL, boolToInt(disabled), toMillis(time.Now()), id); err != nil {
		return fmt.Errorf("updating disabled flag: %w", err)
	}
	return nil
}

// SetUserRecord stores a new OPAQUE registration record and clears the failed-login
// count and any lock.
func (s *Store) SetUserRecord(ctx context.Context, id int64, record []byte) error {
	if err := s.execOne(ctx, setUserRecordSQL, nullableBlob(record), toMillis(time.Now()), id); err != nil {
		return fmt.Errorf("setting user record: %w", err)
	}
	return nil
}

// DeleteUser removes a user and, through foreign keys, their sessions,
// enrollments and stream token. It returns ErrNotFound when no user matched.
func (s *Store) DeleteUser(ctx context.Context, id int64) error {
	if err := s.execOne(ctx, deleteUserSQL, id); err != nil {
		return fmt.Errorf("deleting user: %w", err)
	}
	return nil
}

// AddFailedLogin increments the failed-login count atomically and returns the new count.
func (s *Store) AddFailedLogin(ctx context.Context, id int64) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, addFailedLoginSQL, id).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("recording failed login: %w", notFound(err))
	}
	return count, nil
}

// ResetFailedLogins sets the failed-login count back to zero and clears any lock.
func (s *Store) ResetFailedLogins(ctx context.Context, id int64) error {
	if err := s.execOne(ctx, resetFailedSQL, id); err != nil {
		return fmt.Errorf("resetting failed logins: %w", err)
	}
	return nil
}

// LockUser prevents sign-in until the given time.
func (s *Store) LockUser(ctx context.Context, id int64, until time.Time) error {
	if err := s.execOne(ctx, lockUserSQL, nullMillis(until), id); err != nil {
		return fmt.Errorf("locking user: %w", err)
	}
	return nil
}

func (s *Store) queryUser(ctx context.Context, query string, args ...any) (User, error) {
	u, err := scanUser(s.db.QueryRowContext(ctx, query, args...))
	if err != nil {
		return User{}, fmt.Errorf("querying user: %w", notFound(err))
	}
	return u, nil
}

func scanUser(row rowScanner) (User, error) {
	var (
		u         User
		role      string
		disabled  int
		lockedAt  sql.NullInt64
		createdMs int64
		updatedMs int64
	)
	err := row.Scan(&u.ID, &u.Name, &role, &u.CredentialID, &u.Record, &disabled,
		&u.FailedLogins, &lockedAt, &createdMs, &updatedMs)
	if err != nil {
		return User{}, err
	}
	u.Role = Role(role)
	u.Disabled = disabled != 0
	u.LockedUntil = fromNullMillis(lockedAt)
	u.CreatedAt = fromMillis(createdMs)
	u.UpdatedAt = fromMillis(updatedMs)
	return u, nil
}
