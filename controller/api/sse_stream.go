package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/akimo12345/go-redfish-server/storages"
)

// SSEStream godoc
//
// @Summary		Server-Sent Events Stream
// @Description	Subscribe to real-time BMC events via SSE.
// @Tags			EventService
// @Produce		text/event-stream
// @Security		XAuthToken
// @Success		200	{string}	string"SSE stream"
// @Failure		401	{object}	ErrorResponse
// @Router			/EventService/SSE [get]
func SSEStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "Streaming not supported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher.Flush()

	ch := storages.Exec().SubscribeEvents()
	defer storages.Exec().UnsubscribeEvents(ch)

	for {
		select {
		case <-r.Context().Done():
			return
		case event := <-ch:
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}
