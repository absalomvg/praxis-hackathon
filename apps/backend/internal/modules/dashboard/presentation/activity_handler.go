package presentation

import (
	"contractors-platform/backend/internal/modules/dashboard/domain"
	"net/http"
)

// Activity serves GET /activity: the recent feed, newest first, paged by an opaque cursor.
func (handler *Handler) Activity(writer http.ResponseWriter, request *http.Request) {
	reader := newQueryReader(request.URL.Query())
	limit := reader.limit(DefaultActivityLimit)
	after, err := domain.DecodeActivityCursor(reader.text(QueryParamCursor))
	if err != nil {
		reader.fail(QueryParamCursor, messageInvalidCursor)
	}
	if !reader.ok() {
		writeJSON(writer, http.StatusBadRequest, ErrorResponse{Message: messageInvalidQuery, Errors: reader.errors})
		return
	}
	page, err := handler.service.Activity(request.PathValue(PathParamContractorID), after, limit)
	if err != nil {
		writeFailure(writer, err)
		return
	}
	response := ActivityResponse{Items: toActivityResponses(page.Items)}
	if page.Next != nil {
		cursor := domain.EncodeActivityCursor(*page.Next)
		response.NextCursor = &cursor
	}
	writeJSON(writer, http.StatusOK, response)
}
