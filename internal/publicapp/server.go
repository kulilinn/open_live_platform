// Package publicapp contains the small, dependency-free reference service
// shipped in the public edition of this project.
package publicapp

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultHost = "127.0.0.1"
	defaultPort = "8080"
)

type Server struct {
	mu       sync.RWMutex
	users    map[string]user
	tokens   map[string]string
	rooms    map[string]*room
	nextRoom uint64
}

type user struct {
	Email        string    `json:"email"`
	DisplayName  string    `json:"display_name"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type room struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Owner     string    `json:"owner"`
	CreatedAt time.Time `json:"created_at"`
	Messages  []message `json:"-"`
}

type message struct {
	ID        uint64    `json:"id"`
	RoomID    string    `json:"room_id"`
	Author    string    `json:"author"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

type signupRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type signinRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type roomRequest struct {
	Title string `json:"title"`
}

type messageRequest struct {
	Text string `json:"text"`
}

func NewServer() *Server {
	return &Server{
		users:  make(map[string]user),
		tokens: make(map[string]string),
		rooms:  make(map[string]*room),
	}
}

func Address(host, port string) string {
	if strings.TrimSpace(host) == "" {
		host = defaultHost
	}
	if strings.TrimSpace(port) == "" {
		port = defaultPort
	}
	return host + ":" + port
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("POST /api/auth/signup", s.signup)
	mux.HandleFunc("POST /api/auth/signin", s.signin)
	mux.HandleFunc("GET /api/me", s.authenticated(s.me))
	mux.HandleFunc("GET /api/rooms", s.listRooms)
	mux.HandleFunc("POST /api/rooms", s.authenticated(s.createRoom))
	mux.HandleFunc("GET /api/rooms/{id}", s.getRoom)
	mux.HandleFunc("POST /api/rooms/{id}/messages", s.authenticated(s.createMessage))
	mux.HandleFunc("GET /api/rooms/{id}/messages", s.listMessages)
	return logging(cors(mux))
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) signup(w http.ResponseWriter, r *http.Request) {
	var input signupRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.DisplayName = strings.TrimSpace(input.DisplayName)
	if !validEmail(input.Email) || len(input.Password) < 8 || input.DisplayName == "" {
		writeError(w, http.StatusBadRequest, "email, password (8+ characters), and display_name are required")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.users[input.Email]; exists {
		writeError(w, http.StatusConflict, "account already exists")
		return
	}
	s.users[input.Email] = user{
		Email:        input.Email,
		DisplayName:  input.DisplayName,
		PasswordHash: hashPassword(input.Password),
		CreatedAt:    time.Now().UTC(),
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "created"})
}

func (s *Server) signin(w http.ResponseWriter, r *http.Request) {
	var input signinRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))

	s.mu.RLock()
	account, exists := s.users[input.Email]
	s.mu.RUnlock()
	if !exists || account.PasswordHash != hashPassword(input.Password) {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	token, err := randomToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create session")
		return
	}
	s.mu.Lock()
	s.tokens[token] = input.Email
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (s *Server) me(w http.ResponseWriter, _ *http.Request, email string) {
	s.mu.RLock()
	account := s.users[email]
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, account)
}

func (s *Server) listRooms(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	result := make([]room, 0, len(s.rooms))
	for _, item := range s.rooms {
		result = append(result, *item)
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) createRoom(w http.ResponseWriter, r *http.Request, owner string) {
	var input roomRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" || len(input.Title) > 120 {
		writeError(w, http.StatusBadRequest, "title must contain 1 to 120 characters")
		return
	}

	s.mu.Lock()
	s.nextRoom++
	id := strconv.FormatUint(s.nextRoom, 10)
	created := &room{ID: id, Title: input.Title, Owner: owner, CreatedAt: time.Now().UTC()}
	s.rooms[id] = created
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) getRoom(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	item, exists := s.rooms[r.PathValue("id")]
	if exists {
		copy := *item
		item = &copy
	}
	s.mu.RUnlock()
	if !exists {
		writeError(w, http.StatusNotFound, "room not found")
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) createMessage(w http.ResponseWriter, r *http.Request, author string) {
	var input messageRequest
	if !decodeJSON(w, r, &input) {
		return
	}
	input.Text = strings.TrimSpace(input.Text)
	if input.Text == "" || len(input.Text) > 2000 {
		writeError(w, http.StatusBadRequest, "text must contain 1 to 2000 characters")
		return
	}

	s.mu.Lock()
	item, exists := s.rooms[r.PathValue("id")]
	if !exists {
		s.mu.Unlock()
		writeError(w, http.StatusNotFound, "room not found")
		return
	}
	entry := message{ID: uint64(len(item.Messages) + 1), RoomID: item.ID, Author: author, Text: input.Text, CreatedAt: time.Now().UTC()}
	item.Messages = append(item.Messages, entry)
	s.mu.Unlock()
	writeJSON(w, http.StatusCreated, entry)
}

func (s *Server) listMessages(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	item, exists := s.rooms[r.PathValue("id")]
	var messages []message
	if exists {
		messages = append(messages, item.Messages...)
	}
	s.mu.RUnlock()
	if !exists {
		writeError(w, http.StatusNotFound, "room not found")
		return
	}
	if messages == nil {
		messages = []message{}
	}
	writeJSON(w, http.StatusOK, messages)
}

type authenticatedHandler func(http.ResponseWriter, *http.Request, string)

func (s *Server) authenticated(next authenticatedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		s.mu.RLock()
		email, ok := s.tokens[token]
		s.mu.RUnlock()
		if !ok || token == "" {
			writeError(w, http.StatusUnauthorized, "bearer token required")
			return
		}
		next(w, r, email)
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	defer r.Body.Close()
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := decoder.Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		fmt.Printf("%s %s %s\n", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}

func validEmail(value string) bool {
	return strings.Count(value, "@") == 1 && !strings.ContainsAny(value, " \t\r\n")
}

func hashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

func randomToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}
