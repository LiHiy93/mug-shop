package handler

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"mug-shop/internal/models"
	"mug-shop/internal/repository"
)

type PublicHandler struct {
	templates   *template.Template
	sessionRepo *repository.SessionRepository
	mugRepo     *repository.MugRepository
}

type HomePageData struct {
	Title       string
	Mugs        []models.Mug
	CurrentUser *models.User
}

type MugPageData struct {
	Title       string
	Mug         *models.Mug
	CurrentUser *models.User
	Error       string
	Success     string
}

func NewPublicHandler(
	templates *template.Template,
	sessionRepo *repository.SessionRepository,
	mugRepo *repository.MugRepository,
) *PublicHandler {
	return &PublicHandler{
		templates:   templates,
		sessionRepo: sessionRepo,
		mugRepo:     mugRepo,
	}
}

func (h *PublicHandler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	mugs, err := h.mugRepo.ListActive()
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	data := HomePageData{
		Title:       "Магазин кружек",
		Mugs:        mugs,
		CurrentUser: currentUser,
	}

	err = h.templates.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		http.Error(w, "template render error", http.StatusInternalServerError)
		return
	}
}

func (h *PublicHandler) MugDetails(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, "/mugs/") {
		http.NotFound(w, r)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/mugs/")
	idStr = strings.TrimSpace(idStr)
	if idStr == "" {
		http.NotFound(w, r)
		return
	}

	mugID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	mug, err := h.mugRepo.GetByID(mugID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	if mug == nil || !mug.IsActive {
		http.NotFound(w, r)
		return
	}

	success := ""
	if r.URL.Query().Get("added") == "1" {
		success = "Кружка добавлена в корзину."
	}

	data := MugPageData{
		Title:       mug.Title,
		Mug:         mug,
		CurrentUser: currentUser,
		Success:     success,
	}

	err = h.templates.ExecuteTemplate(w, "mug.html", data)
	if err != nil {
		http.Error(w, "template render error", http.StatusInternalServerError)
		return
	}
}

func (h *PublicHandler) getCurrentUser(r *http.Request) (*models.User, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		if err == http.ErrNoCookie {
			return nil, nil
		}
		return nil, err
	}

	if cookie.Value == "" {
		return nil, nil
	}

	return h.sessionRepo.GetUserByToken(cookie.Value)
}
