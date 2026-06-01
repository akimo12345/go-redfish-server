package storages

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// Session represents an authenticated user session.
type Session struct {
	ODataID   string    `json:"@odata.id"`
	ODataType string    `json:"@odata.type"`
	ID        string    `json:"Id"`
	Name      string    `json:"Name"`
	UserName  string    `json:"UserName"`
	Roles     []string  `json:"Roles"`
	Token     string    `json:"-"`
	CreatedAt time.Time `json:"-"`
}

// SessionStore manages active sessions.
type SessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*Session // keyed by token
}

func newSessionStore() *SessionStore {
	return &SessionStore{sessions: make(map[string]*Session)}
}

func (s *SessionStore) Create(user, role string) *Session {
	token := generateToken()
	id := generateID()
	sess := &Session{
		ODataID:   "/redfish/v1/SessionService/Sessions/" + id,
		ODataType: "#Session.v1_7_0.Session",
		ID:        id,
		Name:      "User Session",
		UserName:  user,
		Roles:     []string{role},
		Token:     token,
		CreatedAt: time.Now(),
	}
	s.mu.Lock()
	s.sessions[token] = sess
	s.mu.Unlock()
	return sess
}

func (s *SessionStore) GetByToken(token string) *Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sessions[token]
}

func (s *SessionStore) GetAll() []*Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*Session, 0, len(s.sessions))
	for _, sess := range s.sessions {
		result = append(result, sess)
	}
	return result
}

func (s *SessionStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for token, sess := range s.sessions {
		if sess.ID == id {
			delete(s.sessions, token)
			return true
		}
	}
	return false
}

func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func generateID() string {
	b := make([]byte, 5)
	rand.Read(b)
	return hex.EncodeToString(b)
}
