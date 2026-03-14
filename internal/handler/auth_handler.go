package handler

import (
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"mug-shop/internal/repository"
)

type AuthHandler struct {
	templates   *template.Template
	userRepo    *repository.UserRepository
	sessionRepo *repository.SessionRepository
}

type RegisterPageData struct {
	Title   string
	Login   string
	Error   string
	Success string
}

type LoginPageData struct {
	Title string
	Login string
	Error string
}

func NewAuthHandler(
	templates *template.Template,
	userRepo *repository.UserRepository,
	sessionRepo *repository.SessionRepository,
) *AuthHandler {
	return &AuthHandler{
		templates:   templates,
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		success := ""
		if r.URL.Query().Get("success") == "1" {
			success = "Аккаунт успешно создан. Теперь можно войти."
		}

		data := RegisterPageData{
			Title:   "Регистрация",
			Success: success,
		}

		err := h.templates.ExecuteTemplate(w, "register.html", data)
		if err != nil {
			http.Error(w, "template render error", http.StatusInternalServerError)
			return
		}

	case http.MethodPost:
		login := strings.TrimSpace(r.FormValue("login"))
		password := r.FormValue("password")

		data := RegisterPageData{
			Title: "Регистрация",
			Login: login,
		}

		if len(login) < 3 {
			data.Error = "Логин должен быть не короче 3 символов."
			err := h.templates.ExecuteTemplate(w, "register.html", data)
			if err != nil {
				http.Error(w, "template render error", http.StatusInternalServerError)
			}
			return
		}

		if len(password) < 6 {
			data.Error = "Пароль должен быть не короче 6 символов."
			err := h.templates.ExecuteTemplate(w, "register.html", data)
			if err != nil {
				http.Error(w, "template render error", http.StatusInternalServerError)
			}
			return
		}

		existingUser, err := h.userRepo.GetByLogin(login)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		if existingUser != nil {
			data.Error = "Такой логин уже занят."
			err := h.templates.ExecuteTemplate(w, "register.html", data)
			if err != nil {
				http.Error(w, "template render error", http.StatusInternalServerError)
			}
			return
		}

		passwordHashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "password hash error", http.StatusInternalServerError)
			return
		}

		err = h.userRepo.Create(login, string(passwordHashBytes), "user")
		if err != nil {
			if err == repository.ErrLoginAlreadyExists {
				data.Error = "Такой логин уже занят."
				renderErr := h.templates.ExecuteTemplate(w, "register.html", data)
				if renderErr != nil {
					http.Error(w, "template render error", http.StatusInternalServerError)
				}
				return
			}

			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/register?success=1", http.StatusSeeOther)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		data := LoginPageData{
			Title: "Вход",
		}

		err := h.templates.ExecuteTemplate(w, "login.html", data)
		if err != nil {
			http.Error(w, "template render error", http.StatusInternalServerError)
			return
		}

	case http.MethodPost:
		login := strings.TrimSpace(r.FormValue("login"))
		password := r.FormValue("password")

		data := LoginPageData{
			Title: "Вход",
			Login: login,
		}

		user, err := h.userRepo.GetByLogin(login)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		if user == nil {
			data.Error = "Неверный логин или пароль."
			err := h.templates.ExecuteTemplate(w, "login.html", data)
			if err != nil {
				http.Error(w, "template render error", http.StatusInternalServerError)
			}
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
		if err != nil {
			data.Error = "Неверный логин или пароль."
			err := h.templates.ExecuteTemplate(w, "login.html", data)
			if err != nil {
				http.Error(w, "template render error", http.StatusInternalServerError)
			}
			return
		}

		rawToken, err := generateSessionToken()
		if err != nil {
			http.Error(w, "session token error", http.StatusInternalServerError)
			return
		}

		expiresAt := time.Now().Add(7 * 24 * time.Hour)

		err = h.sessionRepo.Create(user.ID, rawToken, expiresAt)
		if err != nil {
			http.Error(w, "session create error", http.StatusInternalServerError)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    rawToken,
			Path:     "/",
			Expires:  expiresAt,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("session_token")
	if err == nil && cookie.Value != "" {
		_ = h.sessionRepo.DeleteByToken(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func generateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}
