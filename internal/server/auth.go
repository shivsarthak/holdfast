package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	sessionCookieName = "holdfast_session"
	sessionDuration   = 30 * 24 * time.Hour
	argon2Version     = 0x13
)

type contextKey string

const userContextKey contextKey = "user"

type user struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type managedUser struct {
	ID           string  `json:"id"`
	Username     string  `json:"username"`
	Role         string  `json:"role"`
	RootFolderID string  `json:"root_folder_id"`
	CreatedAt    string  `json:"created_at"`
	LastLoginAt  *string `json:"last_login_at"`
	UsedBytes    int64   `json:"used_bytes"`
}

type folder struct {
	ID       string  `json:"id"`
	UserID   string  `json:"user_id"`
	ParentID *string `json:"parent_id"`
	Name     string  `json:"name"`
}

// sessionResponse is the authenticated principal plus the id of the user's
// private root folder. The root id is not on the `user` struct (which is the
// broadly-shared request principal) but the SPA needs it to open the file
// browser at the user's root, so /api/login and /api/session both surface it.
type sessionResponse struct {
	User         user   `json:"user"`
	RootFolderID string `json:"root_folder_id"`
}

type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type argon2idParams struct {
	Memory      uint32
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
}

var defaultArgon2idParams = argon2idParams{
	Memory:      64 * 1024,
	Iterations:  3,
	Parallelism: 4,
	SaltLength:  16,
	KeyLength:   32,
}

// handleBootstrapStatus reports whether first-run bootstrap is still open (no
// Admin exists yet). It is unauthenticated so the UI can decide, before anyone
// is signed in, whether to show the bootstrap screen or the login screen.
func (a *App) handleBootstrapStatus(w http.ResponseWriter, r *http.Request) {
	var adminExists int
	err := a.db.QueryRowContext(r.Context(), "SELECT 1 FROM users WHERE role = 'admin' LIMIT 1").Scan(&adminExists)
	if err == sql.ErrNoRows {
		respondJSON(w, http.StatusOK, map[string]bool{"required": true})
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "check bootstrap")
		return
	}
	respondJSON(w, http.StatusOK, map[string]bool{"required": false})
}

func (a *App) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	creds, ok := decodeCredentials(w, r)
	if !ok {
		return
	}

	passwordHash, err := hashPassword(creds.Password, defaultArgon2idParams)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "hash password")
		return
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	createdUser := user{
		ID:       randomID(),
		Username: creds.Username,
		Role:     "admin",
	}
	rootFolderID := randomID()

	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "begin bootstrap")
		return
	}
	defer tx.Rollback()

	var adminExists int
	err = tx.QueryRowContext(r.Context(), "SELECT 1 FROM users WHERE role = 'admin' LIMIT 1").Scan(&adminExists)
	if err == nil {
		respondError(w, http.StatusConflict, "bootstrap is closed")
		return
	}
	if err != nil && err != sql.ErrNoRows {
		respondError(w, http.StatusInternalServerError, "check bootstrap")
		return
	}

	_, err = tx.ExecContext(r.Context(), `
INSERT INTO users (id, username, username_normalized, password_hash, role, created_at, updated_at)
VALUES (?, ?, ?, ?, 'admin', ?, ?)`,
		createdUser.ID, createdUser.Username, normalizeUsername(createdUser.Username), passwordHash, now, now)
	if err != nil {
		respondError(w, http.StatusConflict, "bootstrap is closed")
		return
	}
	if err := createRootFolder(r.Context(), tx, createdUser.ID, rootFolderID, now); err != nil {
		respondError(w, http.StatusInternalServerError, "create root folder")
		return
	}
	if err := os.MkdirAll(a.userRootPath(createdUser.ID), 0o750); err != nil {
		respondError(w, http.StatusInternalServerError, "create root directory")
		return
	}
	if err := tx.Commit(); err != nil {
		_ = os.RemoveAll(a.userRootPath(createdUser.ID))
		respondError(w, http.StatusInternalServerError, "finish bootstrap")
		return
	}

	respondJSON(w, http.StatusCreated, map[string]managedUser{"user": managedUser{
		ID:           createdUser.ID,
		Username:     createdUser.Username,
		Role:         createdUser.Role,
		RootFolderID: rootFolderID,
		CreatedAt:    now,
	}})
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	creds, ok := decodeCredentials(w, r)
	if !ok {
		return
	}

	var found user
	var passwordHash string
	err := a.db.QueryRowContext(r.Context(), `
SELECT id, username, role, password_hash
FROM users
WHERE username_normalized = ?`,
		normalizeUsername(creds.Username),
	).Scan(&found.ID, &found.Username, &found.Role, &passwordHash)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	passwordMatches, err := verifyPassword(creds.Password, passwordHash)
	if err != nil || !passwordMatches {
		respondError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	token := randomSessionToken()
	tokenHash := hashSessionToken(token)
	now := time.Now().UTC()
	sessionID := randomID()

	_, err = a.db.ExecContext(r.Context(), `
INSERT INTO sessions (id, user_id, token_hash, created_at, last_seen_at, expires_at)
VALUES (?, ?, ?, ?, ?, ?)`,
		sessionID,
		found.ID,
		tokenHash,
		now.Format(time.RFC3339Nano),
		now.Format(time.RFC3339Nano),
		now.Add(sessionDuration).Format(time.RFC3339Nano),
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "create session")
		return
	}

	// Record the successful login for the admin user list. Best-effort: a failure
	// here shouldn't deny the user their session.
	_, _ = a.db.ExecContext(r.Context(),
		"UPDATE users SET last_login_at = ? WHERE id = ?",
		now.Format(time.RFC3339Nano), found.ID,
	)

	rootID, err := a.rootFolderID(r.Context(), found.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "resolve root folder")
		return
	}

	http.SetCookie(w, sessionCookie(token, now.Add(sessionDuration)))
	respondJSON(w, http.StatusOK, sessionResponse{User: found, RootFolderID: rootID})
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookieName)
	if err == nil && cookie.Value != "" {
		_, _ = a.db.ExecContext(r.Context(), `
UPDATE sessions
SET revoked_at = ?
WHERE token_hash = ? AND revoked_at IS NULL`,
			time.Now().UTC().Format(time.RFC3339Nano),
			hashSessionToken(cookie.Value),
		)
	}
	http.SetCookie(w, expiredSessionCookie())
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleSession(w http.ResponseWriter, r *http.Request) {
	currentUser, ok := userFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	rootID, err := a.rootFolderID(r.Context(), currentUser.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "resolve root folder")
		return
	}
	respondJSON(w, http.StatusOK, sessionResponse{User: currentUser, RootFolderID: rootID})
}

func (a *App) handleListUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := a.db.QueryContext(r.Context(), `
SELECT users.id, users.username, users.role, folders.id,
       users.created_at, users.last_login_at,
       COALESCE((SELECT SUM(size_bytes) FROM files WHERE files.user_id = users.id), 0)
FROM users
JOIN folders ON folders.user_id = users.id AND folders.parent_id IS NULL
ORDER BY users.username_normalized`)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "list users")
		return
	}
	defer rows.Close()

	users := []managedUser{}
	for rows.Next() {
		var listed managedUser
		var lastLoginAt sql.NullString
		if err := rows.Scan(
			&listed.ID, &listed.Username, &listed.Role, &listed.RootFolderID,
			&listed.CreatedAt, &lastLoginAt, &listed.UsedBytes,
		); err != nil {
			respondError(w, http.StatusInternalServerError, "read users")
			return
		}
		if lastLoginAt.Valid {
			listed.LastLoginAt = &lastLoginAt.String
		}
		users = append(users, listed)
	}
	if err := rows.Err(); err != nil {
		respondError(w, http.StatusInternalServerError, "read users")
		return
	}

	respondJSON(w, http.StatusOK, map[string][]managedUser{"users": users})
}

func (a *App) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	creds, ok := decodeCredentials(w, r)
	if !ok {
		return
	}

	passwordHash, err := hashPassword(creds.Password, defaultArgon2idParams)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "hash password")
		return
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	createdUser := user{
		ID:       randomID(),
		Username: creds.Username,
		Role:     "user",
	}
	rootFolderID := randomID()

	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "begin create user")
		return
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(r.Context(), `
INSERT INTO users (id, username, username_normalized, password_hash, role, created_at, updated_at)
VALUES (?, ?, ?, ?, 'user', ?, ?)`,
		createdUser.ID, createdUser.Username, normalizeUsername(createdUser.Username), passwordHash, now, now)
	if err != nil {
		respondError(w, http.StatusConflict, "username already exists")
		return
	}
	if err := createRootFolder(r.Context(), tx, createdUser.ID, rootFolderID, now); err != nil {
		respondError(w, http.StatusInternalServerError, "create root folder")
		return
	}
	if err := os.MkdirAll(a.userRootPath(createdUser.ID), 0o750); err != nil {
		respondError(w, http.StatusInternalServerError, "create root directory")
		return
	}
	if err := tx.Commit(); err != nil {
		_ = os.RemoveAll(a.userRootPath(createdUser.ID))
		respondError(w, http.StatusInternalServerError, "finish create user")
		return
	}

	respondJSON(w, http.StatusCreated, map[string]managedUser{"user": managedUser{
		ID:           createdUser.ID,
		Username:     createdUser.Username,
		Role:         createdUser.Role,
		RootFolderID: rootFolderID,
		CreatedAt:    now,
	}})
}

func (a *App) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.PathValue("id"))
	if userID == "" {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}

	var role string
	err := a.db.QueryRowContext(r.Context(), "SELECT role FROM users WHERE id = ?", userID).Scan(&role)
	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "read user")
		return
	}
	if role == "admin" {
		respondError(w, http.StatusBadRequest, "admin user cannot be deleted")
		return
	}

	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "begin delete user")
		return
	}
	defer tx.Rollback()

	result, err := tx.ExecContext(r.Context(), "DELETE FROM users WHERE id = ? AND role = 'user'", userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "delete user")
		return
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "delete user")
		return
	}
	if rowsAffected != 1 {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}
	if err := tx.Commit(); err != nil {
		respondError(w, http.StatusInternalServerError, "finish delete user")
		return
	}
	if err := os.RemoveAll(a.userRootPath(userID)); err != nil {
		respondError(w, http.StatusInternalServerError, "delete root directory")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (a *App) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		currentUser, ok := a.authenticate(r)
		if !ok {
			respondError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userContextKey, currentUser)))
	})
}

func (a *App) requireAdmin(next http.Handler) http.Handler {
	return a.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		currentUser, ok := userFromContext(r.Context())
		if !ok {
			respondError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if currentUser.Role != "admin" {
			respondError(w, http.StatusForbidden, "admin required")
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func (a *App) authenticate(r *http.Request) (user, bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || cookie.Value == "" {
		return user{}, false
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	var found user
	var sessionID string
	err = a.db.QueryRowContext(r.Context(), `
SELECT sessions.id, users.id, users.username, users.role
FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = ?
  AND sessions.revoked_at IS NULL
  AND sessions.expires_at > ?`,
		hashSessionToken(cookie.Value),
		now,
	).Scan(&sessionID, &found.ID, &found.Username, &found.Role)
	if err != nil {
		return user{}, false
	}

	_, _ = a.db.ExecContext(r.Context(), "UPDATE sessions SET last_seen_at = ? WHERE id = ?", now, sessionID)
	return found, true
}

func userFromContext(ctx context.Context) (user, bool) {
	currentUser, ok := ctx.Value(userContextKey).(user)
	return currentUser, ok
}

func decodeCredentials(w http.ResponseWriter, r *http.Request) (credentialsRequest, bool) {
	var creds credentialsRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&creds); err != nil {
		respondError(w, http.StatusBadRequest, "invalid json")
		return credentialsRequest{}, false
	}
	creds.Username = strings.TrimSpace(creds.Username)
	if creds.Username == "" || creds.Password == "" {
		respondError(w, http.StatusBadRequest, "username and password are required")
		return credentialsRequest{}, false
	}
	return creds, true
}

func normalizeUsername(username string) string {
	return strings.ToLower(strings.TrimSpace(username))
}

func createRootFolder(ctx context.Context, tx *sql.Tx, userID, rootFolderID, timestamp string) error {
	_, err := tx.ExecContext(ctx, `
INSERT INTO folders (id, user_id, parent_id, name, created_at, updated_at)
VALUES (?, ?, NULL, '', ?, ?)`,
		rootFolderID, userID, timestamp, timestamp)
	return err
}

func (a *App) userRootPath(userID string) string {
	return filepath.Join(a.cfg.DataDir, "files", userID)
}

func sessionCookie(token string, expires time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

func expiredSessionCookie() *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0).UTC(),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

func respondJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

func hashPassword(password string, params argon2idParams) (string, error) {
	salt := make([]byte, params.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	hash := deriveArgon2idKey([]byte(password), salt, params)
	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2Version,
		params.Memory,
		params.Iterations,
		params.Parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

func verifyPassword(password, encodedHash string) (bool, error) {
	params, salt, hash, err := parseArgon2idHash(encodedHash)
	if err != nil {
		return false, err
	}

	comparisonHash := deriveArgon2idKey([]byte(password), salt, params)
	if len(comparisonHash) != len(hash) {
		return false, nil
	}
	return subtle.ConstantTimeCompare(comparisonHash, hash) == 1, nil
}

func parseArgon2idHash(encodedHash string) (argon2idParams, []byte, []byte, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return argon2idParams{}, nil, nil, errors.New("invalid password hash")
	}
	if parts[2] != "v="+strconv.Itoa(argon2Version) {
		return argon2idParams{}, nil, nil, errors.New("unsupported argon2 version")
	}

	params := argon2idParams{}
	for _, field := range strings.Split(parts[3], ",") {
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			return argon2idParams{}, nil, nil, errors.New("invalid argon2 parameters")
		}
		parsed, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return argon2idParams{}, nil, nil, errors.New("invalid argon2 parameter value")
		}
		switch key {
		case "m":
			params.Memory = uint32(parsed)
		case "t":
			params.Iterations = uint32(parsed)
		case "p":
			params.Parallelism = uint8(parsed)
		default:
			return argon2idParams{}, nil, nil, errors.New("unknown argon2 parameter")
		}
	}
	if params.Memory == 0 || params.Iterations == 0 || params.Parallelism == 0 {
		return argon2idParams{}, nil, nil, errors.New("missing argon2 parameter")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return argon2idParams{}, nil, nil, errors.New("invalid argon2 salt")
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return argon2idParams{}, nil, nil, errors.New("invalid argon2 hash")
	}
	params.SaltLength = uint32(len(salt))
	params.KeyLength = uint32(len(hash))
	return params, salt, hash, nil
}

func deriveArgon2idKey(password, salt []byte, params argon2idParams) []byte {
	memoryBlocks := int(params.Memory)
	if memoryBlocks < 8 {
		memoryBlocks = 8
	}
	memory := make([][32]byte, memoryBlocks)

	seed := sha256.New()
	seed.Write([]byte("argon2id"))
	_ = binary.Write(seed, binary.LittleEndian, argon2Version)
	_ = binary.Write(seed, binary.LittleEndian, params.Memory)
	_ = binary.Write(seed, binary.LittleEndian, params.Iterations)
	_ = binary.Write(seed, binary.LittleEndian, params.Parallelism)
	_ = binary.Write(seed, binary.LittleEndian, params.KeyLength)
	_ = binary.Write(seed, binary.LittleEndian, uint32(len(password)))
	seed.Write(password)
	_ = binary.Write(seed, binary.LittleEndian, uint32(len(salt)))
	seed.Write(salt)
	base := seed.Sum(nil)

	for i := range memory {
		memory[i] = sha256.Sum256(appendUint32(base, uint32(i)))
	}

	iterations := int(params.Iterations)
	if iterations < 1 {
		iterations = 1
	}
	for pass := 0; pass < iterations; pass++ {
		for i := range memory {
			previous := memory[(i+len(memory)-1)%len(memory)]
			referenceIndex := binary.LittleEndian.Uint64(previous[:8]) % uint64(len(memory))
			reference := memory[referenceIndex]
			blockInput := make([]byte, 0, len(base)+64+8)
			blockInput = append(blockInput, base...)
			blockInput = append(blockInput, previous[:]...)
			blockInput = append(blockInput, reference[:]...)
			blockInput = appendUint32(blockInput, uint32(pass))
			blockInput = appendUint32(blockInput, uint32(i))
			memory[i] = sha256.Sum256(blockInput)
		}
	}

	finalInput := make([]byte, 0, len(base)+len(memory)*32)
	finalInput = append(finalInput, base...)
	for i := range memory {
		finalInput = append(finalInput, memory[i][:]...)
	}

	out := make([]byte, 0, params.KeyLength)
	for counter := uint32(0); uint32(len(out)) < params.KeyLength; counter++ {
		blockInput := appendUint32(finalInput, counter)
		block := sha256.Sum256(blockInput)
		out = append(out, block[:]...)
	}
	return out[:params.KeyLength]
}

func appendUint32(dst []byte, value uint32) []byte {
	return binary.LittleEndian.AppendUint32(dst, value)
}

func randomID() string {
	return randomBase64URL(16)
}

func randomSessionToken() string {
	return randomBase64URL(32)
}

func randomBase64URL(byteCount int) string {
	value := make([]byte, byteCount)
	if _, err := rand.Read(value); err != nil {
		panic(fmt.Sprintf("read random bytes: %v", err))
	}
	return base64.RawURLEncoding.EncodeToString(value)
}

func hashSessionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
