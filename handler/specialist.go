// handler/specialist.go
package handler

import (
	"log"
	"os"

	"tech-support-bot4.0/calendar"
	"tech-support-bot4.0/database"

	"github.com/mattermost/mattermost-server/v6/model"
)

// getAvailableSpecialistID возвращает ID первого свободного специалиста для категории.
// Если все заняты или произошла ошибка — возвращает пустую строку.
func getAvailableSpecialistID(category string, client *model.Client4) string {
	tableName := os.Getenv("Table_name_responsibility")
	if tableName == "" {
		log.Println("Table_name_responsibility не задан, невозможно найти специалиста")
		return ""
	}

	// Получаем всех специалистов по категории
	specialists, err := database.GetSpecialistsByCategory(category, tableName)
	if err != nil {
		log.Printf("Ошибка получения специалистов для категории %s: %v", category, err)
		return ""
	}
	if len(specialists) == 0 {
		log.Printf("Нет специалистов для категории %s", category)
		return ""
	}

	// Перебираем специалистов, проверяя их календарь
	for _, spID := range specialists {
		email := getUserEmail(spID, client)
		if email == "" {
			log.Printf("Не удалось получить email для специалиста %s, пропускаем", spID)
			continue
		}

		busy, err := calendar.IsBusy(email)
		if err != nil {
			log.Printf("Ошибка проверки календаря для %s (%s): %v", spID, email, err)
			continue // пробуем следующего
		}

		if !busy {
			log.Printf("Специалист %s (%s) свободен, выбираем его", spID, email)
			return spID
		}
		log.Printf("Специалист %s (%s) занят сегодня", spID, email)
	}

	log.Printf("Все специалисты категории %s заняты, никто не доступен", category)
	return ""
}

// getUserEmail получает email пользователя через Mattermost API.
func getUserEmail(userID string, client *model.Client4) string {
	user, _, err := client.GetUser(userID, "")
	if err != nil {
		log.Printf("Ошибка получения пользователя %s: %v", userID, err)
		return ""
	}
	return user.Email
}
