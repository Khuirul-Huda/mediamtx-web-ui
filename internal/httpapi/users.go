package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/auth"
	"github.com/Khuirul-Huda/mediamtx-web-playlist/internal/store"
)

const (
	userExistsMessage = "a user with this name exists"
	lastAdminMessage  = "keep at least one active admin"
	roleRuleMessage   = "role must be admin, operator or viewer"
	notFoundMessage   = "not found"
	// enrollPagePrefix is the UI route that takes an enrollment token.
	enrollPagePrefix = "/#/enroll?token="
)

// userJSON is one account as the admin UI reads it.
type userJSON struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Role        store.Role `json:"role"`
	Enrolled    bool       `json:"enrolled"`
	Disabled    bool       `json:"disabled"`
	LockedUntil *time.Time `json:"lockedUntil"`
	CreatedAt   time.Time  `json:"createdAt"`
}

// usersAnswer lists accounts.
type usersAnswer struct {
	Items []userJSON `json:"items"`
}

// enrollAnswer carries the link a user opens to set their password.
type enrollAnswer struct {
	EnrollURL string `json:"enrollUrl"`
}

// userView maps a stored user to its API shape, judging lock state at now.
func userView(u store.User, now time.Time) userJSON {
	return userJSON{
		ID: u.ID, Name: u.Name, Role: u.Role,
		Enrolled: u.Record != nil, Disabled: u.Disabled,
		LockedUntil: lockedUntilOrNil(u.LockedUntil, now),
		CreatedAt:   u.CreatedAt,
	}
}

// lockedUntilOrNil returns the lock time only while it lies in the future; zero or past means null.
func lockedUntilOrNil(until, now time.Time) *time.Time {
	if !until.After(now) {
		return nil
	}
	return &until
}

// enrollURL returns the UI link for an enrollment token.
func enrollURL(token string) string {
	return enrollPagePrefix + url.QueryEscape(token)
}

// handleUsers lists every account.
func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.cfg.Store.ListUsers(r.Context())
	if err != nil {
		writeInternal(w, err)
		return
	}
	now := s.cfg.Clock.Now()
	items := make([]userJSON, 0, len(users))
	for _, u := range users {
		items = append(items, userView(u, now))
	}
	writeJSON(w, http.StatusOK, usersAnswer{Items: items})
}

// createUserBody is the request to add an account.
type createUserBody struct {
	Name string     `json:"name"`
	Role store.Role `json:"role"`
}

// createUserAnswer is the new account and its enrollment link.
type createUserAnswer struct {
	User      userJSON `json:"user"`
	EnrollURL string   `json:"enrollUrl"`
}

// handleUserCreate adds an account and answers the enrollment link the new user opens.
func (s *Server) handleUserCreate(w http.ResponseWriter, r *http.Request) {
	var body createUserBody
	if !readBody(w, r, &body) {
		return
	}
	if !body.Role.Valid() {
		writeError(w, http.StatusBadRequest, roleRuleMessage)
		return
	}
	user, token, err := s.cfg.Auth.CreateUser(r.Context(), normalizeUsername(body.Name), body.Role)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: "user.create", Target: user.Name, Outcome: "ok", Detail: map[string]string{"role": string(user.Role)}})
	writeJSON(w, http.StatusCreated, createUserAnswer{User: userView(user, s.cfg.Clock.Now()), EnrollURL: enrollURL(token)})
}

// updateUserBody changes exactly one of role or disabled.
type updateUserBody struct {
	Role     *store.Role `json:"role"`
	Disabled *bool       `json:"disabled"`
}

// handleUserUpdate changes an account's role, or disables or re-enables it.
func (s *Server) handleUserUpdate(w http.ResponseWriter, r *http.Request) {
	id, ok := userIDFromPath(w, r)
	if !ok {
		return
	}
	var body updateUserBody
	if !readBody(w, r, &body) {
		return
	}
	if (body.Role == nil) == (body.Disabled == nil) {
		writeError(w, http.StatusBadRequest, "send exactly one of role or disabled")
		return
	}
	if body.Disabled != nil && *body.Disabled && principalOf(r).UserID == id {
		writeError(w, http.StatusBadRequest, "you cannot disable your own account")
		return
	}
	user, err := s.cfg.Store.UserByID(r.Context(), id)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	if body.Role != nil {
		s.changeRole(w, r, user, *body.Role)
		return
	}
	if *body.Disabled {
		s.disableUser(w, r, user)
		return
	}
	s.enableUser(w, r, user)
}

// changeRole sets the role of user and answers the updated account.
func (s *Server) changeRole(w http.ResponseWriter, r *http.Request, user store.User, role store.Role) {
	if !role.Valid() {
		writeError(w, http.StatusBadRequest, roleRuleMessage)
		return
	}
	if err := s.cfg.Auth.ChangeRole(r.Context(), user.ID, role); err != nil {
		writeAccountError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: "user.role", Target: user.Name, Outcome: "ok", Detail: map[string]string{"role": string(role)}})
	s.answerUser(w, r, user.ID)
}

// disableUser ends the user's sessions and blocks sign-in.
func (s *Server) disableUser(w http.ResponseWriter, r *http.Request, user store.User) {
	if err := s.cfg.Auth.Disable(r.Context(), user.ID); err != nil {
		writeAccountError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: "user.disable", Target: user.Name, Outcome: "ok"})
	s.answerUser(w, r, user.ID)
}

// enableUser lets a disabled user sign in again.
func (s *Server) enableUser(w http.ResponseWriter, r *http.Request, user store.User) {
	if err := s.cfg.Store.EnableUser(r.Context(), user.ID); err != nil {
		writeAccountError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: "user.enable", Target: user.Name, Outcome: "ok"})
	s.answerUser(w, r, user.ID)
}

// answerUser reloads the account after a change and answers it.
func (s *Server) answerUser(w http.ResponseWriter, r *http.Request, id int64) {
	user, err := s.cfg.Store.UserByID(r.Context(), id)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, userView(user, s.cfg.Clock.Now()))
}

// handleUserReset clears a user's credential and answers a new enrollment link.
func (s *Server) handleUserReset(w http.ResponseWriter, r *http.Request) {
	id, ok := userIDFromPath(w, r)
	if !ok {
		return
	}
	user, err := s.cfg.Store.UserByID(r.Context(), id)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	token, err := s.cfg.Auth.ResetUser(r.Context(), id)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: "user.reset", Target: user.Name, Outcome: "ok"})
	writeJSON(w, http.StatusOK, enrollAnswer{EnrollURL: enrollURL(token)})
}

// handleUserDelete removes an account. An admin cannot delete themself.
func (s *Server) handleUserDelete(w http.ResponseWriter, r *http.Request) {
	id, ok := userIDFromPath(w, r)
	if !ok {
		return
	}
	if principalOf(r).UserID == id {
		writeError(w, http.StatusBadRequest, "you cannot delete your own account")
		return
	}
	user, err := s.cfg.Store.UserByID(r.Context(), id)
	if err != nil {
		writeAccountError(w, err)
		return
	}
	if err := s.cfg.Auth.RemoveUser(r.Context(), id); err != nil {
		writeAccountError(w, err)
		return
	}
	s.audit(r, auditEvent{Action: "user.delete", Target: user.Name, Outcome: "ok"})
	w.WriteHeader(http.StatusNoContent)
}

// userIDFromPath reads the {id} path value. A value that is not a number names no account, so it answers 404.
func userIDFromPath(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, notFoundMessage)
		return 0, false
	}
	return id, true
}

// writeAccountError maps an account error onto an HTTP answer.
func writeAccountError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, notFoundMessage)
	case errors.Is(err, store.ErrConflict):
		writeError(w, http.StatusConflict, userExistsMessage)
	case errors.Is(err, auth.ErrLastAdmin):
		writeError(w, http.StatusConflict, lastAdminMessage)
	case errors.Is(err, auth.ErrBadUsername):
		writeError(w, http.StatusBadRequest, usernameRuleMessage)
	default:
		writeInternal(w, err)
	}
}
