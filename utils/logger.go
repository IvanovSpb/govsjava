package utils

import (
	"log"
	"os"
	"sync"
)

var (
	logger *log.Logger
	once   sync.Once
)

func GetLogger() *log.Logger {
	once.Do(func() {
		logger = log.New(os.Stdout, "[go-microservice] ", log.LstdFlags|log.Lshortfile)
	})
	return logger
}

// Асинхронное логирование действий пользователя
func LogUserActionAsync(action string, userID int) {
	go func() {
		GetLogger().Printf("user action=%s user_id=%d", action, userID)
	}()
}

// Асинхронная отправка уведомлений (заглушка)
func SendNotificationAsync(event string, userID int) {
	go func() {
		GetLogger().Printf("notification event=%s user_id=%d", event, userID)
	}()
}

// Асинхронная обработка ошибок (заглушка)
func HandleErrorAsync(err error) {
	if err == nil {
		return
	}
	go func() {
		GetLogger().Printf("async error: %v", err)
	}()
}