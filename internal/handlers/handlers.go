package handlers

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"path/filepath"

	"github.com/julienschmidt/httprouter"

	"go-starter/internal/config"
	"go-starter/internal/database"
)

// Handlers — коллекция обработчиков
type Handlers struct {
	db        *database.DB
	cfg       *config.Config
	templates *template.Template
}

// New создаёт новый экземпляр обработчиков
func New(db *database.DB, cfg *config.Config) *Handlers {
	h := &Handlers{
		db:  db,
		cfg: cfg,
	}
	h.loadTemplates()
	return h
}

// loadTemplates загружает все шаблоны из директории
func (h *Handlers) loadTemplates() {
	pattern := filepath.Join(h.cfg.Templates.Dir, "*"+h.cfg.Templates.Ext)
	tmpl, err := template.ParseGlob(pattern)
	if err != nil {
		log.Printf("Предупреждение: ошибка загрузки шаблонов: %v", err)
		tmpl = template.New("empty")
	}
	h.templates = tmpl
}

// renderTemplate рендерит шаблон
func (h *Handlers) renderTemplate(w http.ResponseWriter, name string, data interface{}) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("Ошибка рендеринга шаблона %s: %v", name, err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
	}
}

// respondJSON отправляет JSON-ответ
func (h *Handlers) respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// --- Обработчики страниц ---

// Index — главная страница
func (h *Handlers) Index(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	data := map[string]interface{}{
		"Title":   "Главная",
		"Message": "Добро пожаловать!",
	}
	h.renderTemplate(w, "index.html", data)
}

// About — страница "О проекте"
func (h *Handlers) About(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	data := map[string]interface{}{
		"Title":   "О проекте",
		"Message": "Это шаблон Go-проекта с httprouter и SQLite.",
	}
	h.renderTemplate(w, "about.html", data)
}

// --- API обработчики ---

// HealthCheck — проверка работоспособности
func (h *Handlers) HealthCheck(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	h.respondJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// GetUsers — пример API эндпоинта (получение списка пользователей)
func (h *Handlers) GetUsers(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	rows, err := h.db.Query("SELECT id, username, email, created_at FROM users ORDER BY id DESC LIMIT 100")
	if err != nil {
		h.respondJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Ошибка получения данных",
		})
		return
	}
	defer rows.Close()

	type User struct {
		ID        int    `json:"id"`
		Username  string `json:"username"`
		Email     string `json:"email"`
		CreatedAt string `json:"created_at"`
	}

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.CreatedAt); err != nil {
			continue
		}
		users = append(users, u)
	}

	if users == nil {
		users = []User{}
	}

	h.respondJSON(w, http.StatusOK, users)
}
