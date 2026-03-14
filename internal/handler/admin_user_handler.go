package handler

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"mug-shop/internal/models"
	"mug-shop/internal/repository"
)

type AdminUserHandler struct {
	templates   *template.Template
	sessionRepo *repository.SessionRepository
	userRepo    *repository.UserRepository
	cartRepo    *repository.CartRepository
	orderRepo   *repository.OrderRepository
}

type AdminUsersPageData struct {
	Title       string
	CurrentUser *models.User
	Users       []models.AdminUserSummary
}

type AdminUserPageData struct {
	Title       string
	CurrentUser *models.User
	User        *models.User
	CartItems   []models.CartItem
	Orders      []models.Order
	Success     string
	Error       string
}

func NewAdminUserHandler(
	templates *template.Template,
	sessionRepo *repository.SessionRepository,
	userRepo *repository.UserRepository,
	cartRepo *repository.CartRepository,
	orderRepo *repository.OrderRepository,
) *AdminUserHandler {
	return &AdminUserHandler{
		templates:   templates,
		sessionRepo: sessionRepo,
		userRepo:    userRepo,
		cartRepo:    cartRepo,
		orderRepo:   orderRepo,
	}
}

func (h *AdminUserHandler) Users(w http.ResponseWriter, r *http.Request) {
	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	if currentUser == nil || currentUser.Role != "admin" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	users, err := h.userRepo.ListForAdmin()
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	data := AdminUsersPageData{
		Title:       "Админка: пользователи",
		CurrentUser: currentUser,
		Users:       users,
	}

	err = h.templates.ExecuteTemplate(w, "admin_users.html", data)
	if err != nil {
		http.Error(w, "template render error", http.StatusInternalServerError)
		return
	}
}

func (h *AdminUserHandler) UserDetails(w http.ResponseWriter, r *http.Request) {
	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	if currentUser == nil || currentUser.Role != "admin" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	if !strings.HasPrefix(r.URL.Path, "/admin/users/") {
		http.NotFound(w, r)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/admin/users/")
	idStr = strings.TrimSpace(idStr)
	if idStr == "" {
		http.NotFound(w, r)
		return
	}

	userID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	selectedUser, err := h.userRepo.GetByID(userID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if selectedUser == nil {
		http.NotFound(w, r)
		return
	}

	cartItems, err := h.cartRepo.ListByUserID(userID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	orders, err := h.orderRepo.ListByUserID(userID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	success := ""
	if r.URL.Query().Get("updated") == "1" {
		success = "Статус заказа обновлён."
	}

	errorText := ""
	if r.URL.Query().Get("error") == "bad_status" {
		errorText = "Недопустимый статус заказа."
	}

	data := AdminUserPageData{
		Title:       "Профиль пользователя",
		CurrentUser: currentUser,
		User:        selectedUser,
		CartItems:   cartItems,
		Orders:      orders,
		Success:     success,
		Error:       errorText,
	}

	err = h.templates.ExecuteTemplate(w, "admin_user.html", data)
	if err != nil {
		http.Error(w, "template render error", http.StatusInternalServerError)
		return
	}
}

func (h *AdminUserHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	if currentUser == nil || currentUser.Role != "admin" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	orderIDStr := r.FormValue("order_id")
	userIDStr := r.FormValue("user_id")
	status := strings.TrimSpace(r.FormValue("status"))

	orderID, err := strconv.ParseUint(orderIDStr, 10, 64)
	if err != nil {
		http.Error(w, "bad order id", http.StatusBadRequest)
		return
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		http.Error(w, "bad user id", http.StatusBadRequest)
		return
	}

	if !isValidOrderStatus(status) {
		http.Redirect(w, r, "/admin/users/"+userIDStr+"?error=bad_status", http.StatusSeeOther)
		return
	}

	err = h.orderRepo.UpdateStatus(orderID, status)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin/users/"+strconv.FormatUint(userID, 10)+"?updated=1", http.StatusSeeOther)
}

func isValidOrderStatus(status string) bool {
	switch status {
	case "new", "in_progress", "ready", "done", "cancelled":
		return true
	default:
		return false
	}
}

func (h *AdminUserHandler) getCurrentUser(r *http.Request) (*models.User, error) {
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
