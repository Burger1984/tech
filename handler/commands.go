package handler

import (
	"log"
	"strings"

	"github.com/mattermost/mattermost-server/v6/model"
)

// handleDirectMessage обрабатывает личные сообщения боту.
// Бот отвечает только на команды (начинающиеся с "!").
func handleDirectMessage(post *model.Post, botId string, client *model.Client4) {
	msg := post.Message
	username := getUserUsername(post.UserId, client)
	// Если сообщение не начинается с "!" — игнорируем
	if !strings.HasPrefix(msg, "!") {

		log.Printf("В личные сообщения бота отправлено сообщение без ! пользователем %s", username)
		return
	}

	// Разбираем команду
	parts := strings.Fields(msg)
	if len(parts) == 0 {
		return
	}
	command := parts[0]

	switch command {
	case "!myid":
		response := formatMyIdResponse(post.UserId)
		sendDirectMessage(post.UserId, botId, client, response)
	default:
		// Неизвестная команда — отправляем подсказку
		sendDirectMessage(post.UserId, botId, client, "Неизвестная команда. Доступные: `!myid`")
	}
}

// formatMyIdResponse возвращает текст с ID пользователя.
func formatMyIdResponse(userId string) string {
	return "Ваш ID: `" + userId + "`"
}
