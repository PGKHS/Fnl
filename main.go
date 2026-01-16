package main

import (
	"log"
	"net/http"
	"strconv"
	"todo-app/pkg/api"
	"todo-app/pkg/db"
)

func main() {
	config := LoadConfig()

	log.Printf("Инициализация базы данных: %s", config.DBFile)
	if err := db.Init(config.DBFile); err != nil {
		log.Fatal("Ошибка инициализации БД: ", err)
	}
	defer db.Close()

	fs := http.FileServer(http.Dir("./web"))
	http.Handle("/", fs)

	api.Init()

	log.Printf("Сервер запущен на порту %d", config.Port)
	log.Printf("Файл базы данных: %s", config.DBFile)
	log.Printf("Откройте http://localhost:%d в браузере", config.Port)

	err := http.ListenAndServe(":"+strconv.Itoa(config.Port), nil)
	if err != nil {
		log.Fatal("Ошибка запуска сервера: ", err)
	}
}
