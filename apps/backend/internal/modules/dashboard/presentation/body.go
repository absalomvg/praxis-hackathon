package presentation

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

// readBody decodes a single JSON object without unknown fields (415, 413 or 400 otherwise).
func readBody(writer http.ResponseWriter, request *http.Request, target any) bool {
	mediaType, _, err := mime.ParseMediaType(request.Header.Get(headerContentType))
	if err != nil || mediaType != "application/json" {
		writeJSON(writer, http.StatusUnsupportedMediaType, ErrorResponse{Message: messageContentType})
		return false
	}
	request.Body = http.MaxBytesReader(writer, request.Body, 1<<20)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeJSON(writer, http.StatusRequestEntityTooLarge, ErrorResponse{Message: messageTooLarge})
		} else {
			writeJSON(writer, http.StatusBadRequest, ErrorResponse{Message: messageInvalidJSON})
		}
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		writeJSON(writer, http.StatusBadRequest, ErrorResponse{Message: messageOneObject})
		return false
	}
	return true
}
