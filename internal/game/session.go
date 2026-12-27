package game

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/binary"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dv1x3r/amazing-core/internal/game/worldsync"
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/notify"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/clientmessagetype"
)

// detachedSessionTTL is how long a session without connections waits for RELOGIN.
const detachedSessionTTL = 5 * time.Minute

// Session is a logged in player.
type Session struct {
	loginName      string
	sessionOID     types.OID
	conversationID int64

	// platform is for the next connections of the session, only LOGIN has the client version.
	platform gsf.Platform

	// syncToken goes to the client in INIT_LOCATION, it sends it back in SYNC_LOGIN.
	syncToken string

	// player is the player of the session in the world, its state is guarded by worldsync.World
	player *worldsync.Player

	// guarded by SessionManager.mu
	userConn   *gsf.Conn
	syncConn   *gsf.Conn
	detachedAt time.Time
}

// SessionManager keeps the sessions by the RELOGIN token, by the player and by the connection.
type SessionManager struct {
	mu       sync.Mutex
	byToken  map[types.OID]*Session
	byPlayer map[types.OID]*Session
	byConn   map[*gsf.Conn]*Session
}

func NewSessionManager() *SessionManager {
	return &SessionManager{
		byToken:  map[types.OID]*Session{},
		byPlayer: map[types.OID]*Session{},
		byConn:   map[*gsf.Conn]*Session{},
	}
}

// Login starts a new session of the player on the USER connection, an older session of the player is closed.
func (m *SessionManager) Login(conn *gsf.Conn, player *worldsync.Player, loginName string) *Session {
	s := &Session{
		loginName:      loginName,
		sessionOID:     types.OID{Number: randomInt31()},
		conversationID: randomInt31(),
		platform:       conn.Platform(),
		syncToken:      rand.Text(),
		player:         player,
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	m.removeExpiredLocked(time.Now())
	if old, ok := m.byPlayer[player.OID]; ok {
		m.removeLocked(old)
	}
	m.byToken[s.sessionOID] = s
	m.byPlayer[player.OID] = s
	m.bindLocked(conn, s, false)
	return s
}

// Relogin binds the USER connection to the session of the LOGIN response,
// the conversation ID and the login name must match the LOGIN ones.
func (m *SessionManager) Relogin(conn *gsf.Conn, sessionOID types.OID, conversationID int64, loginName string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.byToken[sessionOID]
	if !ok || s.conversationID != conversationID || !strings.EqualFold(s.loginName, loginName) {
		return false
	}
	if s.expired(time.Now()) {
		m.removeLocked(s)
		return false
	}
	m.bindLocked(conn, s, false)
	return true
}

// AttachSync binds the SYNC connection to the session of the player, the token must be the one of INIT_LOCATION.
func (m *SessionManager) AttachSync(conn *gsf.Conn, playerOID types.OID, syncToken string) *Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.byPlayer[playerOID]
	if !ok || s.expired(time.Now()) || subtle.ConstantTimeCompare([]byte(s.syncToken), []byte(syncToken)) != 1 {
		return nil
	}
	m.bindLocked(conn, s, true)
	return s
}

// Logout closes the session of the connection, it can no longer be restored with RELOGIN.
func (m *SessionManager) Logout(conn *gsf.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.byConn[conn]; ok {
		m.revokeLocked(s)
	}
}

// Detach unbinds a closed connection, the session waits detachedSessionTTL for RELOGIN after the last one.
func (m *SessionManager) Detach(conn *gsf.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unbindLocked(conn)
}

// Get returns the session of the connection, or nil before LOGIN.
func (m *SessionManager) Get(conn *gsf.Conn) *Session {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.byConn[conn]
}

// KeepAlive sends the empty interest list to every connection, so an idle one gets data:
// the client closes it after 60 seconds without data (GSFSocketBase.SocketReceiveTimeout) and logs in again.
func (m *SessionManager) KeepAlive() {
	m.mu.Lock()
	conns := slices.Collect(maps.Keys(m.byConn))
	m.mu.Unlock()
	for _, conn := range conns {
		conn.SendNotify(clientmessagetype.INT_LIST, &notify.InterestList{})
	}
}

func (m *SessionManager) bindLocked(conn *gsf.Conn, s *Session, isSync bool) {
	m.unbindLocked(conn)
	old := &s.userConn
	if isSync {
		old = &s.syncConn
	}
	if *old != nil {
		delete(m.byConn, *old)
	}
	*old = conn
	s.detachedAt = time.Time{}
	m.byConn[conn] = s
	conn.SetPlatform(s.platform)
}

func (m *SessionManager) unbindLocked(conn *gsf.Conn) {
	s, ok := m.byConn[conn]
	if !ok {
		return
	}
	delete(m.byConn, conn)
	if s.userConn == conn {
		s.userConn = nil
	}
	if s.syncConn == conn {
		s.syncConn = nil
	}
	if s.userConn == nil && s.syncConn == nil {
		s.detachedAt = time.Now()
	}
}

// revokeLocked makes the session unreachable by RELOGIN and SYNC_LOGIN, its connections stay bound.
func (m *SessionManager) revokeLocked(s *Session) {
	delete(m.byToken, s.sessionOID)
	if m.byPlayer[s.player.OID] == s {
		delete(m.byPlayer, s.player.OID)
	}
}

func (m *SessionManager) removeLocked(s *Session) {
	m.revokeLocked(s)
	for _, conn := range []*gsf.Conn{s.userConn, s.syncConn} {
		if conn != nil {
			delete(m.byConn, conn)
		}
	}
}

func (m *SessionManager) removeExpiredLocked(now time.Time) {
	for _, s := range m.byToken {
		if s.expired(now) {
			m.removeLocked(s)
		}
	}
}

func (s *Session) expired(now time.Time) bool {
	return !s.detachedAt.IsZero() && now.Sub(s.detachedAt) > detachedSessionTTL
}

// randomInt31 fits in 31 bits, the client sends longer numbers back corrupted (GSFBitStream.IntModeX.Put).
func randomInt31() int64 {
	var b [4]byte
	_, _ = rand.Read(b[:])
	return int64(binary.LittleEndian.Uint32(b[:]) >> 1)
}
