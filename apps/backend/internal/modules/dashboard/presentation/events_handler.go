package presentation

import (
	"contractors-platform/backend/internal/modules/dashboard/domain"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

const activityPollInterval = 2 * time.Second

// Events serves GET /events: dashboard.activity from the payment event log.
// Last-Event-ID replays newer items. A comment heartbeat goes out every HeartbeatSeconds.
func (handler *Handler) Events(writer http.ResponseWriter, request *http.Request) {
	contractorID := request.PathValue(PathParamContractorID)
	lastID := request.Header.Get("Last-Event-ID")
	pending, latest, err := handler.service.ChangesSince(contractorID, lastID, lastID != "")
	if err != nil {
		writeFailure(writer, err)
		return
	}
	writer.Header().Set(headerContentType, ContentTypeEventStream)
	writer.Header().Set("Cache-Control", "no-cache")
	writer.Header().Set("Connection", "keep-alive")
	writer.Header().Set("X-Accel-Buffering", "no")
	controller := http.NewResponseController(writer)
	writeFrame := func(frame string) bool {
		_ = controller.SetWriteDeadline(time.Now().Add(time.Duration(HeartbeatSeconds*2) * time.Second))
		if _, err := io.WriteString(writer, frame); err != nil {
			return false
		}
		return controller.Flush() == nil
	}
	cursor := latest
	for _, item := range pending {
		frame := formatActivityEvent(item)
		if frame == "" || !writeFrame(frame) {
			return
		}
		cursor = item.ID
	}
	if !writeFrame(": connected\n\n") {
		return
	}
	heartbeat := time.NewTicker(time.Duration(HeartbeatSeconds) * time.Second)
	poll := time.NewTicker(activityPollInterval)
	defer heartbeat.Stop()
	defer poll.Stop()
	for {
		select {
		case <-request.Context().Done():
			return
		case <-heartbeat.C:
			if !writeFrame(": keep-alive\n\n") {
				return
			}
		case <-poll.C:
			items, head, err := handler.service.ChangesSince(contractorID, cursor, true)
			if err != nil {
				return
			}
			for _, item := range items {
				frame := formatActivityEvent(item)
				if frame == "" || !writeFrame(frame) {
					return
				}
				cursor = item.ID
			}
			if len(items) == 0 && head != "" {
				cursor = head
			}
		}
	}
}

func formatActivityEvent(item domain.ActivityItem) string {
	encoded, err := json.Marshal(toActivityResponses([]domain.ActivityItem{item})[0])
	if err != nil || item.ID == "" {
		return ""
	}
	return "id: " + item.ID + "\nevent: " + EventActivity + "\ndata: " + string(encoded) + "\n\n"
}
