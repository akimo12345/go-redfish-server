// Package storages provides the in-memory data layer for the mock BMC.
package storages

import "github.com/spf13/viper"

// Store is the singleton data store instance.
var store *MemStore

// New initializes the global store.
func New() {
	store = newMemStore()
}

// Exec returns the active store instance.
func Exec() *MemStore {
	return store
}

// MemStore holds all in-memory BMC state.
type MemStore struct {
	power    *PowerStore
	accounts *AccountStore
	sessions *SessionStore
	sensors  *SensorStore
	events   *EventStore
}

func newMemStore() *MemStore {
	s := &MemStore{
		power:    newPowerStore(),
		accounts: newAccountStore(viper.GetString("admin.username"), viper.GetString("admin.password"), viper.GetString("admin.role")),
		sessions: newSessionStore(),
		sensors:  newSensorStore(),
		events:   newEventStore(),
	}
	go s.sensors.simulateLoop()
	return s
}

// Power state delegation
func (m *MemStore) GetPowerState() string { return m.power.Get() }
func (m *MemStore) SetPowerState(state string) {
	m.power.Set(state)
	m.events.Emit(newPowerEvent(state))
}

// Account delegation
func (m *MemStore) Authenticate(user, pass string) *Account {
	return m.accounts.Authenticate(user, pass)
}
func (m *MemStore) GetAccount(id string) *Account { return m.accounts.Get(id) }
func (m *MemStore) GetAllAccounts() []*Account    { return m.accounts.GetAll() }
func (m *MemStore) CreateAccount(user, pass, role string) *Account {
	return m.accounts.Create(user, pass, role)
}
func (m *MemStore) DeleteAccount(id string) bool { return m.accounts.Delete(id) }

// Session delegation
func (m *MemStore) CreateSession(user, role string) *Session { return m.sessions.Create(user, role) }
func (m *MemStore) GetSessionByToken(token string) *Session  { return m.sessions.GetByToken(token) }
func (m *MemStore) GetAllSessions() []*Session               { return m.sessions.GetAll() }
func (m *MemStore) DeleteSession(id string) bool             { return m.sessions.Delete(id) }

// Sensor delegation
func (m *MemStore) GetAllSensors() []*Sensor    { return m.sensors.GetAll() }
func (m *MemStore) GetSensor(id string) *Sensor { return m.sensors.Get(id) }

// Event delegation
func (m *MemStore) SubscribeEvents() chan Event     { return m.events.Subscribe() }
func (m *MemStore) UnsubscribeEvents(ch chan Event) { m.events.Unsubscribe(ch) }
