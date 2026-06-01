package models

import "time"

// Link is a Redfish odata reference
type Link struct {
ODataID string `json:"@odata.id"`
}

// Collection represents a Redfish collection response
type Collection struct {
ODataID     string `json:"@odata.id"`
ODataType   string `json:"@odata.type"`
Name        string `json:"Name"`
Members     []Link `json:"Members"`
MemberCount int    `json:"Members@odata.count"`
}

// ServiceRoot is the Redfish API entry point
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

// ComputerSystem represents a managed server
type ComputerSystem struct {
ODataID    string        `json:"@odata.id"`
ODataType  string        `json:"@odata.type"`
ID         string        `json:"Id"`
Name       string        `json:"Name"`
PowerState string        `json:"PowerState"`
Status     Status        `json:"Status"`
Actions    SystemActions `json:"Actions"`
}

type Status struct {
State  string `json:"State"`
Health string `json:"Health"`
}

type SystemActions struct {
Reset ResetAction `json:"#ComputerSystem.Reset"`
}

type ResetAction struct {
Target     string `json:"target"`
ActionInfo string `json:"@Redfish.ActionInfo"`
}

type ResetRequest struct {
ResetType string `json:"ResetType"`
}

// Manager represents the BMC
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

// Chassis represents a physical enclosure
type Chassis struct {
ODataID     string `json:"@odata.id"`
ODataType   string `json:"@odata.type"`
ID          string `json:"Id"`
Name        string `json:"Name"`
ChassisType string `json:"ChassisType"`
Status      Status `json:"Status"`
Sensors     Link   `json:"Sensors"`
}

// Sensor represents a hardware sensor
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

type Thresholds struct {
UpperCritical *Threshold `json:"UpperCritical,omitempty"`
UpperCaution  *Threshold `json:"UpperCaution,omitempty"`
}

type Threshold struct {
Reading float64 `json:"Reading"`
}

// Account represents a BMC user account
type Account struct {
ODataID   string `json:"@odata.id"`
ODataType string `json:"@odata.type"`
ID        string `json:"Id"`
UserName  string `json:"UserName"`
RoleID    string `json:"RoleId"`
Enabled   bool   `json:"Enabled"`
Locked    bool   `json:"Locked"`
Password  string `json:"-"`
}

type CreateAccountRequest struct {
UserName string `json:"UserName"`
Password string `json:"Password"`
RoleID   string `json:"RoleId"`
}

type UpdateAccountRequest struct {
Password *string `json:"Password,omitempty"`
RoleID   *string `json:"RoleId,omitempty"`
Enabled  *bool   `json:"Enabled,omitempty"`
}

// Session represents an authenticated session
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

// AccountService resource
type AccountService struct {
ODataID           string `json:"@odata.id"`
ODataType         string `json:"@odata.type"`
ID                string `json:"Id"`
Name              string `json:"Name"`
MinPasswordLength int    `json:"MinPasswordLength"`
MaxPasswordLength int    `json:"MaxPasswordLength"`
Accounts          Link   `json:"Accounts"`
}

// SessionService resource
type SessionService struct {
ODataID        string `json:"@odata.id"`
ODataType      string `json:"@odata.type"`
ID             string `json:"Id"`
Name           string `json:"Name"`
ServiceEnabled bool   `json:"ServiceEnabled"`
SessionTimeout int    `json:"SessionTimeout"`
Sessions       Link   `json:"Sessions"`
}

// EventService resource
type EventService struct {
ODataID            string `json:"@odata.id"`
ODataType          string `json:"@odata.type"`
ID                 string `json:"Id"`
Name               string `json:"Name"`
ServiceEnabled     bool   `json:"ServiceEnabled"`
ServerSentEventURI string `json:"ServerSentEventUri"`
}

// Event for SSE
type Event struct {
ODataType string        `json:"@odata.type"`
ID        string        `json:"Id"`
Name      string        `json:"Name"`
Events    []EventRecord `json:"Events"`
}

type EventRecord struct {
EventType         string `json:"EventType"`
Severity          string `json:"Severity"`
Message           string `json:"Message"`
MessageID         string `json:"MessageId"`
OriginOfCondition Link   `json:"OriginOfCondition"`
EventTimestamp    string `json:"EventTimestamp"`
}

// ErrorResponse for Redfish errors
type ErrorResponse struct {
Error RedfishError `json:"error"`
}

type RedfishError struct {
Code    string `json:"code"`
Message string `json:"message"`
}
