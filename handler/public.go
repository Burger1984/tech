// handler/public.go
package handler

import (
	"fmt"
	"log"

	"tech-support-bot4.0/database"

	"github.com/mattermost/mattermost-server/v6/model"
)

func handlePublicMessage(post *model.Post, botId string, client *model.Client4) {
	category, err := classifyMessage(post.Message)
	if err != nil {
		return
	}

	specialistID := getAvailableSpecialistID(category, client)
	if specialistID == "" {
		log.Printf("Нет доступного специалиста для категории %s", category)
		return
	}

	username := getUserUsername(post.UserId, client)
	forwardMsg := fmt.Sprintf(
		"**Новое обращение**\nОт: %s (%s)\nКатегория: %s\n\nСообщение:\n%s",
		username, post.UserId, category, post.Message,
	)

	sentPost := sendDirectMessage(specialistID, botId, client, forwardMsg)
	if sentPost == nil {
		log.Printf("Не удалось отправить сообщение специалисту %s", specialistID)
		return
	}

	// Сохраняем запись с original_post_id = post.Id (исходное сообщение пользователя)
	err = database.SaveReminder(sentPost.Id, specialistID, post.UserId, category, post.Id)
	if err != nil {
		log.Printf("Ошибка сохранения напоминания: %v", err)
	} else {
		log.Printf("Напоминание сохранено для сообщения %s (оригинал %s)", sentPost.Id, post.Id)
	}

	log.Printf("Сообщение от %s переслано специалисту %s (категория %s)", post.UserId, specialistID, category)
}
