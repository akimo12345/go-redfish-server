package store

import (
	"crypto/rand"
	"encoding/hex"
	"math"
	mrand "math/rand"
	"sync"
	"time"

	"github.com/akimo12345/go-redfish-server/internal/models"
)

// Store holds all in-memory state for the mock BMC server.
// It is goroutine-safe via sync.RWMutex.
type Store struct {
	mu         sync.RWMutex
	PowerState string // "On" or "Off"
	Accounts   map[string]*models.Account
	Sessions   map[string]*models.Session // keyed by token
	Sensors    map[string]*models.Sensor
	EventSubs  []chan models.Event // SSE subscriber channels
}

// New creates a Store with default state:
// - Power off
// - One admin account (admin / Passw0rd!)
// - Three mock sensors (CPU temp, fan, inlet temp)
// - Background goroutine simulating sensor fluctuation
func New() *Store {
	s := &Store{
		PowerState: "Off",
		Accounts:   make(map[string]*models.Account),
		Sessions:   make(map[string]*models.Session),
		Sensors:    make(map[string]*models.Sensor),
	}

	// Default admin account
	s.Accounts["admin"] = &models.Account{
		ODataID:   "/redfish/v1/AccountService/Accounts/admin",
		ODataType: "#ManagerAccount.v1_12_0.ManagerAccount",
		ID:        "admin",
		UserName:  "admin",
		RoleID:    "Administrator",
		Password:  "Passw0rd!",
		Enabled:   true,
	}

	// Mock sensors with realistic initial values
	s.Sensors["CPU_Temp"] = &models.Sensor{
		ODataID:      "/redfish/v1/Chassis/chassis/Sensors/CPU_Temp",
		ODataType:    "#Sensor.v1_7_0.Sensor",
		ID:           "CPU_Temp",
		Name:         "CPU Temperature",
		Reading:      42.0,
		ReadingUnits: "Cel",
		Status:       models.Status{State: "Enabled", Health: "OK"},
		Thresholds: &models.Thresholds{
			UpperCritical: &models.Threshold{Reading: 95},
			UpperCaution:  &models.Threshold{Reading: 80},
		},
	}
	s.Sensors["Fan0"] = &models.Sensor{
		ODataID:      "/redfish/v1/Chassis/chassis/Sensors/Fan0",
		ODataType:    "#Sensor.v1_7_0.Sensor",
		ID:           "Fan0",
		Name:         "System Fan 0",
		Reading:      5200,
		ReadingUnits: "RPM",
		Status:       models.Status{State: "Enabled", Health: "OK"},
	}
	s.Sensors["Inlet_Temp"] = &models.Sensor{
		ODataID:      "/redfish/v1/Chassis/chassis/Sensors/Inlet_Temp",
		ODataType:    "#Sensor.v1_7_0.Sensor",
		ID:           "Inlet_Temp",
		Name:         "Inlet Temperature",
		Reading:      28.5,
		ReadingUnits: "Cel",
		Status:       models.Status{State: "Enabled", Health: "OK"},
		Thresholds: &models.Thresholds{
			UpperCritical: &models.Threshold{Reading: 45},
			UpperCaution:  &models.Threshold{Reading: 38},
		},
	}

	// Start background sensor simulation
	go s.simulateSensors()
	return s
}

// simulateSensors adds random fluctuation to sensor readings every 5 seconds.
// Temperature sensors fluctuate +/- 1C, fan sensors +/- 100 RPM.
func (s *Store) simulateSensors() {
	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		s.mu.Lock()
		for _, sensor := range s.Sensors {
			switch sensor.ReadingUnits {
			case "Cel":
				sensor.Reading += (mrand.Float64() - 0.5) * 2
				sensor.Reading = math.Round(sensor.Reading*10) / 10
			case "RPM":
				sensor.Reading += (mrand.Float64() - 0.5) * 200
				sensor.Reading = math.Round(sensor.Reading)
			}
		}
		s.mu.Unlock()
	}
}

// GetPowerState returns the current system power state ("On" or "Off").
func (s *Store) GetPowerState() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.PowerState
}

// SetPowerState updates the power state and emits an SSE event to all subscribers.
func (s *Store) SetPowerState(state string) {
	s.mu.Lock()
	s.PowerState = state
	s.mu.Unlock()

	// Notify all SSE subscribers about the state change
	s.EmitEvent(models.Event{
		ODataType: "#Event.v1_7_0.Event",
		ID:        generateID(),
		Name:      "Power State Change",
		Events: []models.EventRecord{{
			EventType:         "StatusChange",
			Severity:          "OK",
			Message:           "System power state changed to " + state,
			MessageID:         "ResourceEvent.1.0.ResourceStatusChangedOK",
			OriginOfCondition: models.Link{ODataID: "/redfish/v1/Systems/system"},
			EventTimestamp:    time.Now().Format(time.RFC3339),
		}},
	})
}

// Authenticate validates username/password and returns the account if valid.
// Returns nil if credentials are invalid or account is disabled.
func (s *Store) Authenticate(username, password string) *models.Account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, acc := range s.Accounts {
		if acc.UserName == username && acc.Password == password && acc.Enabled {
			return acc
		}
	}
	return nil
}

// CreateSession creates a new authenticated session and returns it.
// The session token is generated randomly and stored as the map key.
func (s *Store) CreateSession(username, role string) *models.Session {
	token := generateToken()
	id := generateID()
	sess := &models.Session{
		ODataID:   "/redfish/v1/SessionService/Sessions/" + id,
		ODataType: "#Session.v1_7_0.Session",
		ID:        id,
		Name:      "User Session",
		UserName:  username,
		Roles:     []string{role},
		Token:     token,
		CreatedAt: time.Now(),
	}
	s.mu.Lock()
	s.Sessions[token] = sess
	s.mu.Unlock()
	return sess
}

// GetSessionByToken looks up a session by its X-Auth-Token value.
func (s *Store) GetSessionByToken(token string) *models.Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Sessions[token]
}

// DeleteSession removes a session by its ID. Returns false if not found.
func (s *Store) DeleteSession(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for token, sess := range s.Sessions {
		if sess.ID == id {
			delete(s.Sessions, token)
			return true
		}
	}
	return false
}

// GetAllSessions returns all active sessions.
func (s *Store) GetAllSessions() []*models.Session {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*models.Session, 0, len(s.Sessions))
	for _, sess := range s.Sessions {
		result = append(result, sess)
	}
	return result
}

// GetAccount returns an account by ID, or nil if not found.
func (s *Store) GetAccount(id string) *models.Account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Accounts[id]
}

// GetAllAccounts returns all registered accounts.
func (s *Store) GetAllAccounts() []*models.Account {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*models.Account, 0, len(s.Accounts))
	for _, acc := range s.Accounts {
		result = append(result, acc)
	}
	return result
}

// CreateAccount adds a new user account to the store.
func (s *Store) CreateAccount(req models.CreateAccountRequest) *models.Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	acc := &models.Account{
		ODataID:   "/redfish/v1/AccountService/Accounts/" + req.UserName,
		ODataType: "#ManagerAccount.v1_12_0.ManagerAccount",
		ID:        req.UserName,
		UserName:  req.UserName,
		Password:  req.Password,
		RoleID:    req.RoleID,
		Enabled:   true,
	}
	s.Accounts[req.UserName] = acc
	return acc
}

// DeleteAccount removes an account by ID. Returns false if not found.
func (s *Store) DeleteAccount(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.Accounts[id]; ok {
		delete(s.Accounts, id)
		return true
	}
	return false
}

// GetAllSensors returns all sensor readings.
func (s *Store) GetAllSensors() []*models.Sensor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*models.Sensor, 0, len(s.Sensors))
	for _, sensor := range s.Sensors {
		result = append(result, sensor)
	}
	return result
}

// GetSensor returns a sensor by ID, or nil if not found.
func (s *Store) GetSensor(id string) *models.Sensor {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Sensors[id]
}

// EmitEvent sends an event to all SSE subscriber channels.
// If a subscriber is slow (channel full), the event is dropped for that subscriber.
func (s *Store) EmitEvent(event models.Event) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, ch := range s.EventSubs {
		select {
		case ch <- event:
		default:
		}
	}
}

// SubscribeEvents creates a new SSE subscription and returns the event channel.
func (s *Store) SubscribeEvents() chan models.Event {
	ch := make(chan models.Event, 10)
	s.mu.Lock()
	s.EventSubs = append(s.EventSubs, ch)
	s.mu.Unlock()
	return ch
}

// UnsubscribeEvents removes a subscriber channel and closes it.
func (s *Store) UnsubscribeEvents(ch chan models.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, sub := range s.EventSubs {
		if sub == ch {
			s.EventSubs = append(s.EventSubs[:i], s.EventSubs[i+1:]...)
			close(ch)
			return
		}
	}
}

// generateToken creates a cryptographically random 32-char hex token.
func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// generateID creates a random 10-char hex identifier.
func generateID() string {
	b := make([]byte, 5)
	rand.Read(b)
	return hex.EncodeToString(b)
}
