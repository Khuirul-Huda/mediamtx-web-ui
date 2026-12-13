package auth

import "errors"

// ErrBadUsername means the username does not match the allowed pattern.
var ErrBadUsername = errors.New("auth: bad username")

// ErrInvalidCredentials means the password or the proof of it was rejected.
var ErrInvalidCredentials = errors.New("auth: invalid credentials")

// ErrUnknownFlow means the flow id is unknown, already used, or expired.
var ErrUnknownFlow = errors.New("auth: unknown or expired flow")

// ErrBusy means too many login or registration flows are pending.
var ErrBusy = errors.New("auth: too many pending flows")

// ErrBadToken means a setup, enrollment or stream token is unknown, used, or expired.
var ErrBadToken = errors.New("auth: bad token")

// ErrSessionInvalid means the session token is unknown, expired, or belongs to a disabled user.
var ErrSessionInvalid = errors.New("auth: session invalid")

// ErrLastAdmin means the change would leave no active administrator.
var ErrLastAdmin = errors.New("auth: last active admin")

// ErrBadRecord means the client's registration record does not decode, so the password cannot be stored.
var ErrBadRecord = errors.New("auth: bad registration record")
