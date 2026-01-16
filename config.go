package main

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	Port   int
	DBFile string
}

func LoadConfig() Config {
	return Config{
		Port:   getPort(),
		DBFile: getDBFile(),
	}
}

func getPort() int {
	envPort := os.Getenv("TODO_PORT")
	if envPort != "" {
		port, err := strconv.Atoi(envPort)
		if err == nil && port > 0 && port < 65536 {
			return port
		}
		log.Printf("Некорректный порт в TODO_PORT: %s. Используем порт по умолчанию.", envPort)
	}
	return 7540
}

func getDBFile() string {
	envDBFile := os.Getenv("TODO_DBFILE")
	if envDBFile != "" {
		return envDBFile
	}
	return "scheduler.db"
}
