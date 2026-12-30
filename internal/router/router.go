package router

import (
	"net/http"

	"github.com/julienschmidt/httprouter"

	"go-starter/internal/config"
	"go-starter/internal/handlers"
)

// New создаёт новый роутер с маршрутами
func New(cfg *config.Config, h *handlers.Handlers) http.Handler {
	router := httprouter.New()

	// Обработка OPTIONS для CORS
	router.GlobalOPTIONS = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Статические файлы
	router.ServeFiles(cfg.Static.Prefix+"*filepath", http.Dir(cfg.Static.Dir))

	// Страницы
	router.GET("/", h.Index)
	router.GET("/about", h.About)

	// API
	router.GET("/api/health", h.HealthCheck)
	router.GET("/api/users", h.GetUsers)

	// Обработчики для 404 и 405
	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Страница не найдена", http.StatusNotFound)
	})
	router.MethodNotAllowed = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Метод не разрешён", http.StatusMethodNotAllowed)
	})

	return router
}
