package publicapp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReferenceFlow(t *testing.T) {
	server := NewServer()
	handler := server.Handler()

	call := func(method, path, token, body string) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		return response
	}

	if response := call(http.MethodPost, "/api/auth/signup", "", `{"email":"demo@example.test","password":"correct-horse","display_name":"Demo"}`); response.Code != http.StatusCreated {
		t.Fatalf("signup status = %d, want %d", response.Code, http.StatusCreated)
	}
	response := call(http.MethodPost, "/api/auth/signin", "", `{"email":"demo@example.test","password":"correct-horse"}`)
	if response.Code != http.StatusOK {
		t.Fatalf("signin status = %d, want %d", response.Code, http.StatusOK)
	}
	var session struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(response.Body).Decode(&session); err != nil {
		t.Fatal(err)
	}
	if session.Token == "" {
		t.Fatal("signin returned an empty token")
	}

	response = call(http.MethodPost, "/api/rooms", session.Token, `{"title":"Community room"}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("room status = %d, want %d", response.Code, http.StatusCreated)
	}
	var created room
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	response = call(http.MethodPost, "/api/rooms/"+created.ID+"/messages", session.Token, `{"text":"hello"}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("message status = %d, want %d", response.Code, http.StatusCreated)
	}
	response = call(http.MethodGet, "/api/rooms/"+created.ID+"/messages", "", "")
	if response.Code != http.StatusOK {
		t.Fatalf("messages status = %d, want %d", response.Code, http.StatusOK)
	}
}

func TestProtectedRoutesRequireBearerToken(t *testing.T) {
	response := NewServer().Handler()
	record := httptest.NewRecorder()
	response.ServeHTTP(record, httptest.NewRequest(http.MethodGet, "/api/me", nil))
	if record.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", record.Code, http.StatusUnauthorized)
	}
}
