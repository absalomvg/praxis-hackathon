package presentation

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"contractors-platform/backend/internal/modules/groups/application"
	"contractors-platform/backend/internal/modules/groups/domain"
)

// Handler publica grupos y cobros programados.
type Handler struct {
	service *application.Service
}

// New prepara el manejador.
func New(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (handler *Handler) ListGroups(writer http.ResponseWriter, request *http.Request) {
	views, _, err := handler.service.ListGroups(request.PathValue("contractorId"))
	if errors.Is(err, domain.ErrVendorNotFound) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.VendorMissingMessage()})
		return
	}
	if err != nil {
		writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
		return
	}
	writeJSON(writer, http.StatusOK, views)
}

func (handler *Handler) CreateGroup(writer http.ResponseWriter, request *http.Request) {
	var input domain.GroupInput
	if !readJSON(writer, request, &input) {
		return
	}
	view, fields, err := handler.service.CreateGroup(request.PathValue("contractorId"), input)
	writeGroup(writer, http.StatusCreated, view, fields, err)
}

func (handler *Handler) UpdateGroup(writer http.ResponseWriter, request *http.Request) {
	var input domain.GroupInput
	if !readJSON(writer, request, &input) {
		return
	}
	view, fields, err := handler.service.UpdateGroup(request.PathValue("contractorId"), request.PathValue("groupId"), input)
	writeGroup(writer, http.StatusOK, view, fields, err)
}

func (handler *Handler) DeleteGroup(writer http.ResponseWriter, request *http.Request) {
	err := handler.service.DeleteGroup(request.PathValue("contractorId"), request.PathValue("groupId"))
	writeEmpty(writer, err)
}

func (handler *Handler) ListSchedules(writer http.ResponseWriter, request *http.Request) {
	views, err := handler.service.ListSchedules(request.PathValue("contractorId"))
	if errors.Is(err, domain.ErrVendorNotFound) {
		writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.VendorMissingMessage()})
		return
	}
	if err != nil {
		writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.SaveMessage()})
		return
	}
	writeJSON(writer, http.StatusOK, views)
}

func (handler *Handler) CreateSchedule(writer http.ResponseWriter, request *http.Request) {
	var input domain.ScheduleInput
	if !readJSON(writer, request, &input) {
		return
	}
	view, fields, err := handler.service.CreateSchedule(request.PathValue("contractorId"), input)
	writeSchedule(writer, http.StatusCreated, view, fields, err)
}

func (handler *Handler) UpdateSchedule(writer http.ResponseWriter, request *http.Request) {
	var input domain.ScheduleInput
	if !readJSON(writer, request, &input) {
		return
	}
	view, fields, err := handler.service.UpdateSchedule(request.PathValue("contractorId"), request.PathValue("scheduleId"), input)
	writeSchedule(writer, http.StatusOK, view, fields, err)
}

func (handler *Handler) Pause(writer http.ResponseWriter, request *http.Request) {
	view, err := handler.service.Pause(request.PathValue("contractorId"), request.PathValue("scheduleId"))
	writeSchedule(writer, http.StatusOK, view, nil, err)
}

func (handler *Handler) Resume(writer http.ResponseWriter, request *http.Request) {
	view, err := handler.service.Resume(request.PathValue("contractorId"), request.PathValue("scheduleId"))
	writeSchedule(writer, http.StatusOK, view, nil, err)
}

func (handler *Handler) Run(writer http.ResponseWriter, request *http.Request) {
	view, fields, err := handler.service.Run(request.Context(), request.PathValue("contractorId"), request.PathValue("scheduleId"))
	if len(fields) > 0 {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]any{"message": domain.ReviewMessage(), "errors": fields})
		return
	}
	if errors.Is(err, domain.ErrCollector) {
		writeJSON(writer, http.StatusBadGateway, map[string]string{"message": domain.PeyMessage()})
		return
	}
	writeSchedule(writer, http.StatusOK, view, nil, err)
}

func (handler *Handler) DeleteSchedule(writer http.ResponseWriter, request *http.Request) {
	err := handler.service.DeleteSchedule(request.PathValue("contractorId"), request.PathValue("scheduleId"))
	writeEmpty(writer, err)
}

func writeGroup(writer http.ResponseWriter, status int, view domain.GroupView, fields map[string]string, err error) {
	if len(fields) > 0 {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]any{"message": domain.ReviewMessage(), "errors": fields})
		return
	}
	if writeFailure(writer, err) {
		return
	}
	writeJSON(writer, status, view)
}

func writeSchedule(writer http.ResponseWriter, status int, view domain.ScheduleView, fields map[string]string, err error) {
	if len(fields) > 0 {
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]any{"message": domain.ReviewMessage(), "errors": fields})
		return
	}
	if writeFailure(writer, err) {
		return
	}
	writeJSON(writer, status, view)
}

func writeEmpty(writer http.ResponseWriter, err error) {
	if writeFailure(writer, err) {
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func writeFailure(writer http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, domain.ErrVendorNotFound):
		writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.VendorMissingMessage()})
	case errors.Is(err, domain.ErrGroupNotFound):
		writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.GroupMissingMessage()})
	case errors.Is(err, domain.ErrScheduleNotFound):
		writeJSON(writer, http.StatusNotFound, map[string]string{"message": domain.ScheduleMissingMessage()})
	case errors.Is(err, domain.ErrNoActiveMembers):
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"message": domain.NoActiveMessage()})
	case errors.Is(err, domain.ErrClientMissing):
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"message": domain.ClientMissingMessage()})
	case errors.Is(err, domain.ErrPaused):
		writeJSON(writer, http.StatusUnprocessableEntity, map[string]string{"message": domain.PausedMessage()})
	default:
		writeJSON(writer, http.StatusInternalServerError, map[string]string{"message": domain.RunMessage()})
	}
	return true
}

func readJSON(writer http.ResponseWriter, request *http.Request, dest any) bool {
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeJSON(writer, http.StatusUnsupportedMediaType, map[string]string{"message": domain.ContentTypeMessage()})
		return false
	}
	request.Body = http.MaxBytesReader(writer, request.Body, 1<<20)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeJSON(writer, http.StatusRequestEntityTooLarge, map[string]string{"message": domain.TooLargeMessage()})
		} else {
			writeJSON(writer, http.StatusBadRequest, map[string]string{"message": domain.JSONMessage()})
		}
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"message": domain.OneObjectMessage()})
		return false
	}
	return true
}

func writeJSON(writer http.ResponseWriter, status int, payload any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(payload)
}
