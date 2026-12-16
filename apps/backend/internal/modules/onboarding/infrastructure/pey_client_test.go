package infrastructure

import (
	"context"
	"contractors-platform/backend/internal/modules/onboarding/domain"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPeyClientPostsBankAccount(t *testing.T) {
	var auth, path, body string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		auth = request.Header.Get("Authorization")
		path = request.URL.Path
		raw, _ := io.ReadAll(request.Body)
		body = string(raw)
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"id":"01BANK","codiStatus":"PENDING"}`))
	}))
	defer server.Close()
	payload, err := NewPeyClient(server.URL, "secret").Register(context.Background(), []byte(`{"clabe":"002010077777777771"}`))
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer secret" || path != "/bank-account" || !strings.Contains(body, "002010077777777771") || !strings.Contains(string(payload), "01BANK") {
		t.Fatalf("auth=%s path=%s body=%s payload=%s", auth, path, body, payload)
	}
}

func TestPeyClientRejectsNonSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusConflict)
		_, _ = writer.Write([]byte(`{"id":"01BANK","codiStatus":"PENDING"}`))
	}))
	defer server.Close()
	_, err := NewPeyClient(server.URL, "secret").Register(context.Background(), []byte(`{}`))
	var rejected *domain.PeyRejection
	if !errors.As(err, &rejected) || rejected.Status != http.StatusConflict || !strings.Contains(string(rejected.Body), "01BANK") {
		t.Fatalf("err=%v", err)
	}
}

func TestUnavailablePeyDoesNotCallNetwork(t *testing.T) {
	if _, err := NewUnavailablePey().Register(context.Background(), []byte(`{}`)); err == nil {
		t.Fatal("expected unavailable pey")
	}
}

func TestPeyClientLooksUpBankAccount(t *testing.T) {
	var auth, method, path string
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		auth = request.Header.Get("Authorization")
		method = request.Method
		path = request.URL.Path
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"id":"01BANK","codiStatus":"ACTIVE"}`))
	}))
	defer server.Close()
	payload, err := NewPeyClient(server.URL, "secret").Lookup(context.Background(), "01BANK")
	if err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer secret" || method != http.MethodGet || path != "/bank-account/01BANK" || !strings.Contains(string(payload), "ACTIVE") {
		t.Fatalf("auth=%s method=%s path=%s payload=%s", auth, method, path, payload)
	}
}
