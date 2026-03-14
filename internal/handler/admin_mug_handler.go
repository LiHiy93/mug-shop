package handler

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"mug-shop/internal/models"
	"mug-shop/internal/repository"
)

type AdminMugHandler struct {
	templates   *template.Template
	sessionRepo *repository.SessionRepository
	mugRepo     *repository.MugRepository
}

type AdminMugsPageData struct {
	Title           string
	CurrentUser     *models.User
	Mugs            []models.Mug
	Error           string
	Success         string
	FormTitle       string
	FormPrice       string
	FormDescription string
}

type AdminMugEditPageData struct {
	Title           string
	CurrentUser     *models.User
	Mug             *models.Mug
	Error           string
	Success         string
	FormTitle       string
	FormPrice       string
	FormDescription string
}

func NewAdminMugHandler(
	templates *template.Template,
	sessionRepo *repository.SessionRepository,
	mugRepo *repository.MugRepository,
) *AdminMugHandler {
	return &AdminMugHandler{
		templates:   templates,
		sessionRepo: sessionRepo,
		mugRepo:     mugRepo,
	}
}

func (h *AdminMugHandler) Mugs(w http.ResponseWriter, r *http.Request) {
	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	if currentUser == nil || currentUser.Role != "admin" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	switch r.Method {
	case http.MethodGet:
		success := ""
		switch {
		case r.URL.Query().Get("success") == "1":
			success = "Кружка успешно добавлена."
		case r.URL.Query().Get("updated") == "1":
			success = "Кружка успешно обновлена."
		case r.URL.Query().Get("toggled") == "1":
			success = "Статус кружки изменён."
		}

		h.renderPage(w, currentUser, AdminMugsPageData{
			Title:       "Админка: кружки",
			Success:     success,
			CurrentUser: currentUser,
		})

	case http.MethodPost:
		err := r.ParseMultipartForm(32 << 20)
		if err != nil {
			http.Error(w, "multipart form error", http.StatusBadRequest)
			return
		}

		title := strings.TrimSpace(r.FormValue("title"))
		priceStr := strings.TrimSpace(r.FormValue("price"))
		description := strings.TrimSpace(r.FormValue("description"))

		data := AdminMugsPageData{
			Title:           "Админка: кружки",
			CurrentUser:     currentUser,
			FormTitle:       title,
			FormPrice:       priceStr,
			FormDescription: description,
		}

		if title == "" {
			data.Error = "Название кружки обязательно."
			h.renderPage(w, currentUser, data)
			return
		}

		normalizedPrice := strings.ReplaceAll(priceStr, ",", ".")
		price, err := strconv.ParseFloat(normalizedPrice, 64)
		if err != nil || price <= 0 {
			data.Error = "Цена должна быть положительным числом."
			h.renderPage(w, currentUser, data)
			return
		}

		var fileHeaders []*multipart.FileHeader
		if r.MultipartForm != nil {
			fileHeaders = r.MultipartForm.File["images"]
		}

		savedPaths, err := saveUploadedImages(fileHeaders)
		if err != nil {
			data.Error = err.Error()
			h.renderPage(w, currentUser, data)
			return
		}

		mainImagePath := ""
		if len(savedPaths) > 0 {
			mainImagePath = savedPaths[0]
		}

		mugID, err := h.mugRepo.Create(title, price, description, mainImagePath)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}

		err = h.mugRepo.AddImages(mugID, savedPaths)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/admin/mugs?success=1", http.StatusSeeOther)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *AdminMugHandler) Edit(w http.ResponseWriter, r *http.Request) {
	currentUser, err := h.getCurrentUser(r)
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}

	if currentUser == nil || currentUser.Role != "admin" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	idStr := strings.TrimSpace(r.URL.Query().Get("id"))
	if idStr == "" {
		http.NotFound(w, r)
		return
	}

	mugID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	mug, err := h.mugRepo.GetByID(mugID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if mug == nil {
		http.NotFound(w, r)
		return
	}

	switch r.Method {
	case http.MethodGet:
		data := AdminMugEditPageData{
			Title:           "Редактирование кружки",
			CurrentUser:     currentUser,
			Mug:             mug,
			FormTitle:       mug.Title,
			FormPrice:       strconv.FormatFloat(mug.Price, 'f', 2, 64),
			FormDescription: mug.Description,
		}

		err = h.templates.ExecuteTemplate(w, "admin_mug_edit.html", data)
		if err != nil {
			http.Error(w, "template render error", http.StatusInternalServerError)
			return
		}

	case http.MethodPost:
		err := r.ParseMultipartForm(32 << 20)
		if err != nil {
			http.Error(w, "multipart form error", http.StatusBadRequest)
			return
		}

		title := strings.TrimSpace(r.FormValue("title"))
		priceStr := strings.TrimSpace(r.FormValue("price"))
		description := strings.TrimSpace(r.FormValue("description"))

		data := AdminMugEditPageData{
			Title:           "Редактирование кружки",
			CurrentUser:     currentUser,
			Mug:             mug,
			FormTitle:       title,
			FormPrice:       priceStr,
			FormDescription: description,
		}

		if title == "" {
			data.Error = "Название кружки обязательно."
			err = h.templates.ExecuteTemplate(w, "admin_mug_edit.html", data)
			if err != nil {
				http.Error(w, "template render error", http.StatusInternalServerError)
			}
			return
		}

		normalizedPrice := strings.ReplaceAll(priceStr, ",", ".")
		price, err := strconv.ParseFloat(normalizedPrice, 64)
		if err != nil || price <= 0 {
			data.Error = "Цена должна быть положительным числом."
			err = h.templates.ExecuteTemplate(w, "admin_mug_edit.html", data)
			if err != nil {
				http.Error(w, "template render error", http.StatusInternalServerError)
			}
			return
		}

		var fileHeaders []*multipart.FileHeader
		if r.MultipartForm != nil {
			fileHeaders = r.MultipartForm.File["images"]
		}

		savedPaths, err := saveUploadedImages(fileHeaders)
		if err != nil {
			data.Error = err.Error()
			renderErr := h.templates.ExecuteTemplate(w, "admin_mug_edit.html", data)
			if renderErr != nil {
				http.Error(w, "template render error", http.StatusInternalServerError)
			}
			return
		}

		imagePath := mug.ImagePath
		replaceImage := false

		if len(savedPaths) > 0 {
			imagePath = savedPaths[0]
			replaceImage = true
		}

		err = h.mugRepo.Update(mugID, title, price, description, imagePath, replaceImage)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}

		if len(savedPaths) > 0 {
			err = h.mugRepo.AddImages(mugID, savedPaths)
			if err != nil {
				http.Error(w, "database error", http.StatusInternalServerError)
				return
			}
		}

		http.Redirect(w, r, "/admin/mugs?updated=1", http.StatusSeeOther)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *AdminMugHandler) ToggleActive(w http.ResponseWriter, r *http.Request) {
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

	idStr := strings.TrimSpace(r.FormValue("id"))
	newActiveStr := strings.TrimSpace(r.FormValue("new_active"))

	mugID, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		http.Error(w, "bad mug id", http.StatusBadRequest)
		return
	}

	newActive := false
	if newActiveStr == "1" || strings.EqualFold(newActiveStr, "true") {
		newActive = true
	}

	err = h.mugRepo.SetActive(mugID, newActive)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin/mugs?toggled=1", http.StatusSeeOther)
}

func (h *AdminMugHandler) renderPage(w http.ResponseWriter, currentUser *models.User, data AdminMugsPageData) {
	mugs, err := h.mugRepo.ListAll()
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	data.Mugs = mugs
	data.CurrentUser = currentUser

	err = h.templates.ExecuteTemplate(w, "admin_mugs.html", data)
	if err != nil {
		http.Error(w, "template render error", http.StatusInternalServerError)
		return
	}
}

func (h *AdminMugHandler) getCurrentUser(r *http.Request) (*models.User, error) {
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

func saveUploadedImages(fileHeaders []*multipart.FileHeader) ([]string, error) {
	if len(fileHeaders) == 0 {
		return nil, nil
	}

	err := os.MkdirAll(filepath.Join("uploads", "mugs"), 0755)
	if err != nil {
		return nil, fmt.Errorf("не удалось создать папку uploads/mugs")
	}

	var savedPaths []string

	for _, fileHeader := range fileHeaders {
		ext := strings.ToLower(filepath.Ext(fileHeader.Filename))

		switch ext {
		case ".jpg", ".jpeg", ".png", ".webp":
		default:
			return nil, fmt.Errorf("разрешены только файлы .jpg, .jpeg, .png, .webp")
		}

		src, err := fileHeader.Open()
		if err != nil {
			return nil, fmt.Errorf("не удалось открыть файл")
		}

		randomName, err := generateRandomHex(16)
		if err != nil {
			src.Close()
			return nil, fmt.Errorf("не удалось сгенерировать имя файла")
		}

		fileName := randomName + ext
		fileSystemPath := filepath.Join("uploads", "mugs", fileName)

		dst, err := os.Create(fileSystemPath)
		if err != nil {
			src.Close()
			return nil, fmt.Errorf("не удалось сохранить файл")
		}

		_, err = io.Copy(dst, src)
		src.Close()
		dst.Close()
		if err != nil {
			return nil, fmt.Errorf("не удалось записать файл")
		}

		savedPaths = append(savedPaths, "/uploads/mugs/"+fileName)
	}

	return savedPaths, nil
}

func generateRandomHex(n int) (string, error) {
	bytes := make([]byte, n)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(bytes), nil
}
