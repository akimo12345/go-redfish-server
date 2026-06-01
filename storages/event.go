package storages

import (
	"sync"
	"time"
)

// Event is the SSE event payload.
type Event struct {
	ODataType string        `json:"@odata.type"`
	ID        string        `json:"Id"`
	Name      string        `json:"Name"`
	Events    []EventRecord `json:"Events"`
}

// EventRecord is a single event entry.
type EventRecord struct {
	EventType         string `json:"EventType"`
	Severity          string `json:"Severity"`
	Message           string `json:"Message"`
	MessageID         string `json:"MessageId"`
	OriginOfCondition Link   `json:"OriginOfCondition"`
	EventTimestamp    string `json:"EventTimestamp"`
}

// Link for event references.
type Link struct {
	ODataID string `json:"@odata.id"`
}

// EventStore manages SSE subscribers.
type EventStore struct {
	mu   sync.RWMutex
	subs []chan Event
}

func newEventStore() *EventStore {
	return &EventStore{}
}

func (e *EventStore) Emit(event Event) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, ch := range e.subs {
		select {
		case ch <- event:
		default:
		}
	}
}

func (e *EventStore) Subscribe() chan Event {
	ch := make(chan Event, 10)
	e.mu.Lock()
	e.subs = append(e.subs, ch)
	e.mu.Unlock()
	return ch
}

func (e *EventStore) Unsubscribe(ch chan Event) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i, sub := range e.subs {
		if sub == ch {
			e.subs = append(e.subs[:i], e.subs[i+1:]...)
			close(ch)
			return
		}
	}
}

func newPowerEvent(state string) Event {
	return Event{
		ODataType: "#Event.v1_7_0.Event",
		ID:        generateID(),
		Name:      "Power State Change",
		Events: []EventRecord{{
			EventType:         "StatusChange",
			Severity:          "OK",
			Message:           "System power state changed to " + state,
			MessageID:         "ResourceEvent.1.0.ResourceStatusChangedOK",
			OriginOfCondition: Link{ODataID: "/redfish/v1/Systems/system"},
			EventTimestamp:    time.Now().Format(time.RFC3339),
		}},
	}
}
