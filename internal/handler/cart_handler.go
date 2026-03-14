package handler

import (
	"html/template"
	"net/http"
	"strconv"

	"mug-shop/internal/models"
	"mug-shop/internal/repository"
)

type CartHandler struct {
	templates   *template.Template
	sessionRepo *repository.SessionRepository
	cartRepo    *repository.CartRepository
	mugRepo     *repository.MugRepository
	orderRepo   *repository.OrderRepository
}

type CartPageData struct {
	Title       string
	CurrentUser *models.User
	Items       []models.CartItem
	Success     string
	Error       string
	Total       float64
}

func NewCartHandler(
	templates *template.Template,
	sessionRepo *repository.SessionRepository,
	cartRepo *repository.CartRepository,
	mugRepo *repository.MugRepository,
	orderRepo *repository.OrderRepository,
) *CartHandler {
	return &CartHandler{
		templates:   templates,
		sessionRepo: sessionRepo,
		cartRepo:    cartRepo,
		mugRepo:     mugRepo,
		orderRepo:   orderRepo,
	}
}

func (h *CartHandler) View(w http.ResponseWriter, r *http.Request) {
	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	if currentUser == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	items, err := h.cartRepo.ListByUserID(currentUser.ID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	var total float64
	for _, item := range items {
		total += float64(item.Quantity) * item.MugPrice
	}

	success := ""
	if r.URL.Query().Get("added") == "1" {
		success = "Кружка добавлена в корзину."
	}

	errorText := ""
	if r.URL.Query().Get("error") == "empty" {
		errorText = "Нельзя подтвердить пустую корзину."
	}

	data := CartPageData{
		Title:       "Корзина",
		CurrentUser: currentUser,
		Items:       items,
		Success:     success,
		Error:       errorText,
		Total:       total,
	}

	err = h.templates.ExecuteTemplate(w, "cart.html", data)
	if err != nil {
		http.Error(w, "template render error", http.StatusInternalServerError)
		return
	}
}

func (h *CartHandler) Add(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	if currentUser == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	mugIDStr := r.FormValue("mug_id")
	mugID, err := strconv.ParseUint(mugIDStr, 10, 64)
	if err != nil {
		http.Error(w, "bad mug id", http.StatusBadRequest)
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

	err = h.cartRepo.Add(currentUser.ID, mugID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/cart?added=1", http.StatusSeeOther)
}

func (h *CartHandler) Remove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	if currentUser == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	itemIDStr := r.FormValue("item_id")
	itemID, err := strconv.ParseUint(itemIDStr, 10, 64)
	if err != nil {
		http.Error(w, "bad item id", http.StatusBadRequest)
		return
	}

	err = h.cartRepo.RemoveByIDAndUserID(itemID, currentUser.ID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/cart", http.StatusSeeOther)
}

func (h *CartHandler) Confirm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	if currentUser == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	err = h.orderRepo.CreateFromCart(currentUser.ID)
	if err != nil {
		if err == repository.ErrCartEmpty {
			http.Redirect(w, r, "/cart?error=empty", http.StatusSeeOther)
			return
		}

		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/my-orders?success=1", http.StatusSeeOther)
}

func (h *CartHandler) getCurrentUser(r *http.Request) (*models.User, error) {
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
