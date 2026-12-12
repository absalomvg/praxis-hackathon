package presentation

import (
	"contractors-platform/backend/internal/modules/dashboard/domain"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// queryReader reads list parameters and collects per-parameter errors (400).
type queryReader struct {
	values url.Values
	errors map[string]string
}

func newQueryReader(values url.Values) *queryReader {
	return &queryReader{values: values, errors: map[string]string{}}
}

func (reader *queryReader) fail(name, message string) { reader.errors[name] = message }

func (reader *queryReader) text(name string) string {
	return strings.TrimSpace(reader.values.Get(name))
}

// search returns the search text; when present it must have SearchMinLength..255 characters.
func (reader *queryReader) search() string {
	value := reader.text(QueryParamSearch)
	if value != "" && (utf8.RuneCountInString(value) < SearchMinLength || utf8.RuneCountInString(value) > 255) {
		reader.fail(QueryParamSearch, messageInvalidQuery)
	}
	return value
}

// date returns an AAAA-MM-DD parameter, or "" when absent.
func (reader *queryReader) date(name string) string {
	value := reader.text(name)
	if value == "" {
		return ""
	}
	if _, err := time.Parse(DateLayout, value); err != nil {
		reader.fail(name, messageInvalidDate)
		return ""
	}
	return value
}

// dateRange returns from/to and checks their order.
func (reader *queryReader) dateRange() (string, string) {
	from, to := reader.date(QueryParamFrom), reader.date(QueryParamTo)
	if from != "" && to != "" && from > to {
		reader.fail(QueryParamFrom, messageRangeInverted)
	}
	return from, to
}

func (reader *queryReader) limit(fallback int) int {
	raw := reader.text(QueryParamLimit)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 || value > MaxListLimit {
		reader.fail(QueryParamLimit, messageInvalidQuery)
		return fallback
	}
	return value
}

func (reader *queryReader) offset() int {
	offset, err := domain.DecodeCursor(reader.text(QueryParamCursor))
	if err != nil {
		reader.fail(QueryParamCursor, messageInvalidCursor)
	}
	return offset
}

func (reader *queryReader) boolean(name string) *bool {
	raw := reader.text(name)
	if raw == "" {
		return nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		reader.fail(name, messageInvalidQuery)
		return nil
	}
	return &value
}

// oneOf returns the parameter when it is one of allowed (or "" when absent).
func (reader *queryReader) oneOf(name string, allowed ...string) string {
	value := reader.text(name)
	if value == "" {
		return ""
	}
	for _, candidate := range allowed {
		if value == candidate {
			return value
		}
	}
	reader.fail(name, messageInvalidQuery)
	return ""
}

func (reader *queryReader) ok() bool { return len(reader.errors) == 0 }

func nextCursor(offset int, hasNext bool) *string {
	if !hasNext {
		return nil
	}
	cursor := domain.EncodeCursor(offset)
	return &cursor
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
