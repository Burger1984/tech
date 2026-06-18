package handler

import (
	"log"

	"github.com/mattermost/mattermost-server/v6/model"
)

// sendDirectMessage отправляет личное сообщение и возвращает созданный пост (или nil при ошибке).
func sendDirectMessage(userId, botId string, client *model.Client4, message string) *model.Post {
	directChannel, _, err := client.CreateDirectChannel(botId, userId)
	if err != nil {
		log.Printf("Ошибка создания директ-канала с %s: %v", userId, err)
		return nil
	}
	post := &model.Post{
		ChannelId: directChannel.Id,
		Message:   message,
	}
	createdPost, _, err := client.CreatePost(post)
	if err != nil {
		log.Printf("Ошибка отправки ЛС пользователю %s: %v", userId, err)
		return nil
	}
	return createdPost
}

// getUserUsername возвращает username пользователя.
func getUserUsername(userId string, client *model.Client4) string {
	user, _, err := client.GetUser(userId, "")
	if err != nil || user == nil {
		log.Printf("Не удалось получить username для %s: %v", userId, err)
		return userId
	}
	return user.Username
}
