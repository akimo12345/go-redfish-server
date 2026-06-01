package api

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse is the standard Redfish error format.
type ErrorResponse struct {
	Error RedfishError `json:"error"`
}

// RedfishError contains the error code and message.
type RedfishError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeJSON serializes v to JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError writes a Redfish-formatted error response.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{
		Error: RedfishError{
			Code:    "Base.1.0.GeneralError",
			Message: msg,
		},
	})
}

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
