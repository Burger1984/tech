package handler

import (
	"log"
	"os"

	"github.com/mattermost/mattermost-server/v6/model"
	"tech-support-bot4.0/database"
)

// HandlePost — точка входа для всех новых сообщений.
func HandlePost(post *model.Post, botId string, client *model.Client4) {
	// 1. Игнорируем свои сообщения
	if post.UserId == botId {
		return
	}

	// 2. Определяем, нужно ли обрабатывать сообщение и требуется ли проверка is_our
	shouldProcess, needIsOurCheck := shouldProcessMessage(post.ChannelId, client)
	if !shouldProcess {
		return
	}

	// 3. Для публичного канала проверяем, не "свой" ли пользователь
	if needIsOurCheck {
		tableName := os.Getenv("Table_name_IS_OUR")
		if tableName == "" {
			log.Println("TABLE_NAME не задан, проверка is_our пропущена")
		} else {
			if database.IsOurUser(post.UserId, tableName) {
				log.Printf("Пользователь %s помечен как is_our, игнорируем", post.UserId)
				return
			}
		}
	}

	// 4. Определяем тип канала (личный или публичный)
	isDirect := isDirectChannel(post.ChannelId, client)

	// 5. Личный канал — обрабатываем команды или отправляем категорию
	if isDirect {
		handleDirectMessage(post, botId, client)
		return
	}

	// 6. Публичный канал — пересылаем специалисту
	handlePublicMessage(post, botId, client)
}

// shouldProcessMessage решает, нужно ли обрабатывать сообщение,
// и требуется ли проверка is_our (true для публичного канала операторов).
func shouldProcessMessage(channelId string, client *model.Client4) (process bool, needIsOurCheck bool) {
	allowedChannelID := os.Getenv("OPERATOR_CHANNEL_ID")

	if isDirectChannel(channelId, client) {
		log.Printf("Сообщение в личном канале")
		return true, false
	}

	if allowedChannelID != "" && channelId == allowedChannelID {
		log.Printf("Сообщение в канале операторов")
		return true, true
	}

	return false, false
}

// isDirectChannel возвращает true, если канал является личным (директ).
func isDirectChannel(channelId string, client *model.Client4) bool {
	channel, _, err := client.GetChannel(channelId, "")
	if err != nil {
		log.Printf("Не удалось получить канал %s: %v", channelId, err)
		return false
	}
	return channel.Type == model.ChannelTypeDirect
}
func HandleReactionEvent(reaction *model.Reaction, botId string, client *model.Client4) {
	HandleReaction(reaction, botId, client)
}
