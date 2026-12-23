package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// создаю структуру сервера с полями для логгера и http-сервера
type Server struct {
	Logger *log.Logger
	Server *http.Server
}

// функция, в которой создается http-роутер
// принимает log.Logger и возвращает экземпляр структуры сервера
func NewServer(logger *log.Logger) *Server {
	//
	mux := http.NewServeMux()

	// мои хендлеры
	mux.HandleFunc("/", handlers.BaseHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)

	// экземпляр структуры http.server
	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	//
	return &Server{
		Logger: logger,
		Server: httpServer,
	}
}
