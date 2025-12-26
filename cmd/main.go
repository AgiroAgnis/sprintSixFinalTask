package main

// TO DO:
// 1) логгер
// 2) создать сервер с помощью функции из пакета server
// и запустить его
// 3) если при запуске сервера возникают ошибка,
// нужно вывести их с помощью логгера на уровне Fatal

import (
	"log"
	"os"

	server "github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// создание логгера
	logger := log.New(os.Stdout, "morseDecoder-server: ", log.Ldate|log.Ltime|log.Lshortfile)

	// импорт и запуск сервера
	srv := server.NewServer(logger)
	err := srv.HTTPServer.ListenAndServe()
	if err != nil {
		logger.Fatal(err)
	}
}
