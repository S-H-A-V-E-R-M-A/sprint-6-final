package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	// создаю логгер
	logger := log.New(os.Stdout, "SERVER : ", log.LstdFlags)

	logger.Println("старт сервера")

	// создаю сервер из пакета server и запускаю его
	serv := server.NewServer(logger)

	if err := serv.Server.ListenAndServe(); err != nil {
		logger.Printf("ошибка запуска сервера: %v", err)
	}

}
