package server

// TO DO:
// 1) Создать структуру сервера с полями для логгера (log.Logger)
// и http-сервера (http.Server)
// 2) Создать функцию, в которой нужно создать http-роутер.
// Функция принимает log.Logger и возвращает экземпляр
// структуры вашего сервера
// 3) Зарегестрирвать хендлеры в http-роутере
// 4) Создать экземпляр структуры http.Server
// Для настройки сервера использовать следующие поля:
// Addr — используйте порт 8080.
// Handler — передайте ваш http-роутер.
// ErrorLog — передайте ваш логгер.
// ReadTimeout — таймаут для чтения. 5 секунд.
// WriteTimeout — таймаут для записи. 10 секунд.
// IdleTimeout — таймаут ожидания следующего запроса. 15 секунд.
// 5) Вернуть сслыку на сервер

import (
	"log"
	"net/http"
	"time"

	handlers "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Logger     *log.Logger
	HTTPServer *http.Server
}

func NewServer(logger *log.Logger) *Server {
	// создание роутера
	router := http.NewServeMux()

	// регистрация хендлеров
	router.HandleFunc("/", handlers.IndexHandler)

	router.HandleFunc("/upload", handlers.UploadHandler)

	// создание экземпляра http-сервера
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// возврат ссылки на сервер
	return &Server{
		Logger:     logger,
		HTTPServer: srv,
	}
}
