package fintech

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
)

type handler struct{ service *Service }

func NewHandler(service *Service) http.Handler {
	h := &handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /signup", h.signup)
	mux.HandleFunc("POST /login", h.login)
	mux.HandleFunc("POST /payments", h.payment)
	mux.HandleFunc("GET /audit/notifications", h.audit)
	return mux
}

func (h *handler) signup(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email        string `json:"email"`
		Password     string `json:"password"`
		CaptchaToken string `json:"captcha_token"`
	}
	if !decode(w, r, &input) {
		return
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	userID, err := h.service.Signup(r.Context(), input.Email, input.Password, input.CaptchaToken, host)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"user_id": userID})
}

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !decode(w, r, &input) {
		return
	}
	sessionID, err := h.service.Login(input.Email, input.Password)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: "session", Value: sessionID, Path: "/", HttpOnly: true,
		Secure: true, SameSite: http.SameSiteStrictMode, MaxAge: 1800,
	})
	writeJSON(w, http.StatusOK, map[string]string{"status": "authenticated"})
}

func (h *handler) payment(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.authenticate(w, r)
	if !ok {
		return
	}
	var input struct {
		ID       string `json:"id"`
		Amount   int64  `json:"amount_cents"`
		Currency string `json:"currency"`
	}
	if !decode(w, r, &input) {
		return
	}
	event := h.service.RecordPayment(userID, input.ID, input.Amount, input.Currency)
	writeJSON(w, http.StatusCreated, event)
}

func (h *handler) audit(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.authenticate(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, h.service.Notifications())
}

func (h *handler) authenticate(w http.ResponseWriter, r *http.Request) (string, bool) {
	cookie, err := r.Cookie("session")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
		return "", false
	}
	userID, err := h.service.UserForSession(cookie.Value)
	if errors.Is(err, ErrInvalidSession) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "authentication required"})
		return "", false
	}
	return userID, true
}

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
