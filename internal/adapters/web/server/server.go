package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/meow-Kil/KeyboardsGO/internal/adapters/web/server/dto"
	"github.com/meow-Kil/KeyboardsGO/internal/core/ports"
)

type Server struct {
	srv        *http.Server
	mux        *http.ServeMux
	keyboard   ports.KeyboardService
	keycapType ports.KeycapTypeService
	user       ports.UserService
	sessionsMu sync.RWMutex
	sessions   map[string]Session
}

type Session struct {
	UserID  uint
	Login   string
	IsAdmin bool
	Expires time.Time
}

// ----- HTTP helpers -----

func (s *Server) enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) writeJson(w http.ResponseWriter, data any) {
	s.writeJsonStatus(w, http.StatusOK, data)
}

func (s *Server) writeJsonStatus(w http.ResponseWriter, status int, data any) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(jsonData)
}

func (s *Server) fail(w http.ResponseWriter, status int, msg string) {
	s.writeJsonStatus(w, status, dto.ErrorResponse{Success: false, Error: msg})
}

func (s *Server) parseId(w http.ResponseWriter, r *http.Request) uint {
	id := r.PathValue("id")
	_id, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		s.fail(w, http.StatusBadRequest, "Некорректный ID")
		return 0
	}
	return uint(_id)
}

func (s *Server) parseObject(w http.ResponseWriter, r *http.Request, obj interface{}) error {
	return json.NewDecoder(r.Body).Decode(obj)
}

// ----- Sessions -----

func (s *Server) getSession(r *http.Request) *Session {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil
	}

	token := parts[1]

	s.sessionsMu.RLock()
	session, exists := s.sessions[token]
	s.sessionsMu.RUnlock()

	if !exists {
		return nil
	}

	if time.Now().After(session.Expires) {
		s.sessionsMu.Lock()
		delete(s.sessions, token)
		s.sessionsMu.Unlock()
		return nil
	}

	return &session
}

func (s *Server) isAuthorized(r *http.Request) bool {
	return s.getSession(r) != nil
}

func (s *Server) isAdminAuthorized(r *http.Request) bool {
	session := s.getSession(r)
	if session == nil {
		return false
	}
	return session.IsAdmin
}

func (s *Server) generateSessionToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(b)
}

// cleanupExpiredSessions удаляет протухшие сессии. Вызывается из фоновой горутины.
func (s *Server) cleanupExpiredSessions() {
	s.sessionsMu.Lock()
	defer s.sessionsMu.Unlock()

	now := time.Now()
	removed := 0
	for token, session := range s.sessions {
		if now.After(session.Expires) {
			delete(s.sessions, token)
			removed++
		}
	}
	if removed > 0 {
		log.Printf("session cleanup: removed %d expired sessions", removed)
	}
}

func (s *Server) runSessionCleanup(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("session cleanup goroutine stopped")
			return
		case <-ticker.C:
			s.cleanupExpiredSessions()
		}
	}
}

// ----- Handlers -----

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	type RegisterRequest struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}

	var req RegisterRequest
	if err := s.parseObject(w, r, &req); err != nil {
		s.fail(w, http.StatusBadRequest, "Некорректный запрос")
		return
	}

	// is_admin принудительно false: публичная регистрация не даёт прав админа.
	user, err := s.user.Register(ctx, req.Login, req.Password, false)
	if err != nil {
		switch {
		case errors.Is(err, ports.ErrInvalidInput):
			s.fail(w, http.StatusBadRequest, "Логин и пароль обязательны")
		case errors.Is(err, ports.ErrUserExists):
			s.fail(w, http.StatusConflict, "Пользователь с таким логином уже существует")
		default:
			s.fail(w, http.StatusInternalServerError, "Ошибка регистрации: "+err.Error())
		}
		return
	}

	s.writeJsonStatus(w, http.StatusCreated, dto.RegisterResponse{
		Success: true,
		Message: "Пользователь успешно зарегистрирован",
		UserID:  user.ID,
		Login:   user.Login,
		IsAdmin: user.IsAdmin,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	type LoginRequest struct {
		Login     string `json:"login"`
		Password  string `json:"password"`
		LoginType string `json:"login_type,omitempty"`
	}

	var req LoginRequest
	if err := s.parseObject(w, r, &req); err != nil {
		s.fail(w, http.StatusBadRequest, "Некорректный запрос")
		return
	}

	user, err := s.user.Authenticate(ctx, req.Login, req.Password)
	if err != nil {
		s.fail(w, http.StatusUnauthorized, "Неверный логин или пароль")
		return
	}

	if req.LoginType == "admin" && !user.IsAdmin {
		s.fail(w, http.StatusForbidden, "У вас нет прав доступа к админ-панели")
		return
	}

	token := s.generateSessionToken()
	s.sessionsMu.Lock()
	s.sessions[token] = Session{
		UserID:  user.ID,
		Login:   user.Login,
		IsAdmin: user.IsAdmin,
		Expires: time.Now().Add(24 * time.Hour),
	}
	s.sessionsMu.Unlock()

	redirect := "/user.html"
	if req.LoginType == "admin" {
		redirect = "/admin.html"
	}

	s.writeJson(w, dto.AuthResponse{
		Success:  true,
		Message:  "Авторизация успешна",
		UserID:   user.ID,
		Login:    user.Login,
		IsAdmin:  user.IsAdmin,
		Token:    token,
		Redirect: redirect,
	})
}

// ----- Lifecycle -----

func New(
	addr string,
	keyboard ports.KeyboardService,
	keycapType ports.KeycapTypeService,
	user ports.UserService,
	staticPath string,
) *Server {
	mux := http.NewServeMux()
	fileServer := http.FileServer(http.Dir(staticPath))
	mux.Handle("/", fileServer)

	server := &Server{
		keyboard:   keyboard,
		keycapType: keycapType,
		user:       user,
		mux:        mux,
		sessions:   make(map[string]Session),
	}

	srv := http.Server{
		Addr:              addr,
		Handler:           server.enableCORS(mux),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	server.srv = &srv

	return server
}

func (s *Server) Run(ctx context.Context) error {
	s.MuxKeyboard()
	s.MuxKeycapType()

	// Фоновая горутина чистки сессий.
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.runSessionCleanup(ctx)
	}()

	// HTTP-сервер.
	errCh := make(chan error, 1)
	go func() {
		err := s.srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		log.Println("shutdown signal received")

		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := s.srv.Shutdown(shutCtx); err != nil {
			return fmt.Errorf("server shutdown: %w", err)
		}
		<-errCh
		wg.Wait()
		return nil
	case err := <-errCh:
		wg.Wait()
		return err
	}
}