package models

import "time"

// Link represents a Redfish OData reference link.
type Link struct {
	ODataID string `json:"@odata.id"`
}

// Collection represents a generic Redfish resource collection.
type Collection struct {
	ODataID     string `json:"@odata.id"`
	ODataType   string `json:"@odata.type"`
	Name        string `json:"Name"`
	Members     []Link `json:"Members"`
	MemberCount int    `json:"Members@odata.count"`
}

// ServiceRoot is the Redfish API entry point (/redfish/v1).
// It provides links to all top-level resource collections.
type ServiceRoot struct {
	ODataID        string `json:"@odata.id"`
	ODataType      string `json:"@odata.type"`
	ID             string `json:"Id"`
	Name           string `json:"Name"`
	RedfishVersion string `json:"RedfishVersion"`
	UUID           string `json:"UUID"`
	Systems        Link   `json:"Systems"`
	Chassis        Link   `json:"Chassis"`
	Managers       Link   `json:"Managers"`
	AccountService Link   `json:"AccountService"`
	SessionService Link   `json:"SessionService"`
	EventService   Link   `json:"EventService"`
}

// ComputerSystem represents a managed compute node.
// It tracks power state and available reset actions.
type ComputerSystem struct {
	ODataID    string        `json:"@odata.id"`
	ODataType  string        `json:"@odata.type"`
	ID         string        `json:"Id"`
	Name       string        `json:"Name"`
	PowerState string        `json:"PowerState"`
	Status     Status        `json:"Status"`
	Actions    SystemActions `json:"Actions"`
}

// Status represents the health and operational state of a resource.
type Status struct {
	State  string `json:"State"`
	Health string `json:"Health"`
}

// SystemActions contains available actions for a ComputerSystem.
type SystemActions struct {
	Reset ResetAction `json:"#ComputerSystem.Reset"`
}

// ResetAction describes the reset action endpoint and its metadata.
type ResetAction struct {
	Target     string `json:"target"`
	ActionInfo string `json:"@Redfish.ActionInfo"`
}

// ResetRequest is the request body for ComputerSystem.Reset action.
// Valid ResetType values: On, ForceOff, GracefulShutdown, ForceRestart, GracefulRestart, PowerCycle
type ResetRequest struct {
	ResetType string `json:"ResetType"`
}

// Manager represents the BMC (Baseboard Management Controller) itself.
type Manager struct {
	ODataID         string `json:"@odata.id"`
	ODataType       string `json:"@odata.type"`
	ID              string `json:"Id"`
	Name            string `json:"Name"`
	ManagerType     string `json:"ManagerType"`
	PowerState      string `json:"PowerState"`
	Model           string `json:"Model"`
	FirmwareVersion string `json:"FirmwareVersion"`
	DateTime        string `json:"DateTime"`
	Status          Status `json:"Status"`
}

// Chassis represents a physical server enclosure.
type Chassis struct {
	ODataID     string `json:"@odata.id"`
	ODataType   string `json:"@odata.type"`
	ID          string `json:"Id"`
	Name        string `json:"Name"`
	ChassisType string `json:"ChassisType"`
	Status      Status `json:"Status"`
	Sensors     Link   `json:"Sensors"`
}

// Sensor represents a hardware sensor reading (temperature, fan speed, etc).
type Sensor struct {
	ODataID      string      `json:"@odata.id"`
	ODataType    string      `json:"@odata.type"`
	ID           string      `json:"Id"`
	Name         string      `json:"Name"`
	Reading      float64     `json:"Reading"`
	ReadingUnits string      `json:"ReadingUnits"`
	Status       Status      `json:"Status"`
	Thresholds   *Thresholds `json:"Thresholds,omitempty"`
}

// Thresholds defines critical and caution threshold values for a sensor.
type Thresholds struct {
	UpperCritical *Threshold `json:"UpperCritical,omitempty"`
	UpperCaution  *Threshold `json:"UpperCaution,omitempty"`
}

// Threshold is a single threshold value.
type Threshold struct {
	Reading float64 `json:"Reading"`
}

// Account represents a BMC user account for authentication and authorization.
type Account struct {
	ODataID   string `json:"@odata.id"`
	ODataType string `json:"@odata.type"`
	ID        string `json:"Id"`
	UserName  string `json:"UserName"`
	RoleID    string `json:"RoleId"`
	Enabled   bool   `json:"Enabled"`
	Locked    bool   `json:"Locked"`
	Password  string `json:"-"` // Never exposed in API responses
}

// CreateAccountRequest is the request body for creating a new account.
type CreateAccountRequest struct {
	UserName string `json:"UserName"`
	Password string `json:"Password"`
	RoleID   string `json:"RoleId"`
}

// UpdateAccountRequest is the request body for patching an existing account.
type UpdateAccountRequest struct {
	Password *string `json:"Password,omitempty"`
	RoleID   *string `json:"RoleId,omitempty"`
	Enabled  *bool   `json:"Enabled,omitempty"`
}

// Session represents an authenticated user session.
// Token is used as X-Auth-Token header value and never returned in response body.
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

// AccountService is the top-level account management resource.
type AccountService struct {
	ODataID           string `json:"@odata.id"`
	ODataType         string `json:"@odata.type"`
	ID                string `json:"Id"`
	Name              string `json:"Name"`
	MinPasswordLength int    `json:"MinPasswordLength"`
	MaxPasswordLength int    `json:"MaxPasswordLength"`
	Accounts          Link   `json:"Accounts"`
}

// SessionService is the session management resource.
type SessionService struct {
	ODataID        string `json:"@odata.id"`
	ODataType      string `json:"@odata.type"`
	ID             string `json:"Id"`
	Name           string `json:"Name"`
	ServiceEnabled bool   `json:"ServiceEnabled"`
	SessionTimeout int    `json:"SessionTimeout"`
	Sessions       Link   `json:"Sessions"`
}

// EventService provides Server-Sent Events (SSE) for real-time notifications.
type EventService struct {
	ODataID            string `json:"@odata.id"`
	ODataType          string `json:"@odata.type"`
	ID                 string `json:"Id"`
	Name               string `json:"Name"`
	ServiceEnabled     bool   `json:"ServiceEnabled"`
	ServerSentEventURI string `json:"ServerSentEventUri"`
}

// Event is the SSE event payload sent to subscribers.
type Event struct {
	ODataType string        `json:"@odata.type"`
	ID        string        `json:"Id"`
	Name      string        `json:"Name"`
	Events    []EventRecord `json:"Events"`
}

// EventRecord is a single event entry within an Event message.
type EventRecord struct {
	EventType         string `json:"EventType"`
	Severity          string `json:"Severity"`
	Message           string `json:"Message"`
	MessageID         string `json:"MessageId"`
	OriginOfCondition Link   `json:"OriginOfCondition"`
	EventTimestamp    string `json:"EventTimestamp"`
}

// ErrorResponse is the standard Redfish error response format.
type ErrorResponse struct {
	Error RedfishError `json:"error"`
}

// RedfishError contains the error code and human-readable message.
type RedfishError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
