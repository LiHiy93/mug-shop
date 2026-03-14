package handler

import (
	"html/template"
	"net/http"

	"mug-shop/internal/models"
	"mug-shop/internal/repository"
)

type OrderHandler struct {
	templates   *template.Template
	sessionRepo *repository.SessionRepository
	orderRepo   *repository.OrderRepository
}

type MyOrdersPageData struct {
	Title       string
	CurrentUser *models.User
	Orders      []models.Order
	Success     string
}

func NewOrderHandler(
	templates *template.Template,
	sessionRepo *repository.SessionRepository,
	orderRepo *repository.OrderRepository,
) *OrderHandler {
	return &OrderHandler{
		templates:   templates,
		sessionRepo: sessionRepo,
		orderRepo:   orderRepo,
	}
}

func (h *OrderHandler) MyOrders(w http.ResponseWriter, r *http.Request) {
	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	if currentUser == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	orders, err := h.orderRepo.ListByUserID(currentUser.ID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	success := ""
	if r.URL.Query().Get("success") == "1" {
		success = "Заказ успешно подтверждён."
	}

	data := MyOrdersPageData{
		Title:       "Мои заказы",
		CurrentUser: currentUser,
		Orders:      orders,
		Success:     success,
	}

	err = h.templates.ExecuteTemplate(w, "my_orders.html", data)
	if err != nil {
		http.Error(w, "template render error", http.StatusInternalServerError)
		return
	}
}

func (h *OrderHandler) getCurrentUser(r *http.Request) (*models.User, error) {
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
