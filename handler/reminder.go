// handler/reminder.go
package handler

import (
	"log"
	"time"

	"tech-support-bot4.0/database"

	"github.com/mattermost/mattermost-server/v6/model"
)

// StartReminderChecker запускает фоновую проверку напоминаний.
func StartReminderChecker(botId string, client *model.Client4) {
	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		for range ticker.C {
			checkReminders(botId, client)
		}
	}()
	log.Println("Сервис напоминаний запущен")
}

func checkReminders(botId string, client *model.Client4) {
	records, err := database.GetUnresolvedReminders()
	if err != nil {
		log.Printf("Ошибка получения записей для напоминаний: %v", err)
		return
	}
	for _, rec := range records {
		reminderMsg := "**Напоминание:** Вы получили это обращение снова, потому что его не отметили решённым."
		sendDirectMessage(rec.SpecialistUserID, botId, client, reminderMsg)

		if err := database.MarkReminded(rec.ID); err != nil {
			log.Printf("Ошибка обновления reminded_at: %v", err)
		} else {
			log.Printf("Напоминание отправлено специалисту %s (сообщение %s)", rec.SpecialistUserID, rec.PostID)
		}
	}
}

// HandleReaction обрабатывает реакцию ✅ на исходное сообщение.
func HandleReaction(reaction *model.Reaction, botId string, client *model.Client4) {
	if reaction.EmojiName != "white_check_mark" {
		return
	}

	// Ищем запись по original_post_id (исходное сообщение пользователя)
	reminder, err := database.GetReminderByOriginalPostID(reaction.PostId)
	if err != nil {
		// Нет записи – не наше сообщение
		return
	}

	// Проверяем, что реакцию поставил именно отправитель (sender)
	if reaction.UserId != reminder.SenderUserID {
		log.Printf("Реакцию поставил не отправитель (%s), а %s – игнорируем", reminder.SenderUserID, reaction.UserId)
		return
	}

	// Помечаем как resolved
	if err := database.MarkResolved(reminder.PostID); err != nil {
		log.Printf("Ошибка отметки resolved: %v", err)
	} else {
		log.Printf("Сообщение %s помечено как resolved (реакция отправителя)", reminder.PostID)
	}
}
