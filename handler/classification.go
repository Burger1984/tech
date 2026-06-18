package handler

import (
	"log"

	"tech-support-bot4.0/yandex"
)

// classifyMessage вызывает внешний классификатор и логирует ошибку.
// Возвращает категорию или пустую строку при ошибке.
func classifyMessage(text string) (string, error) {
	category, err := yandex.Classify(text)
	if err != nil {
		log.Printf("Ошибка классификации текста: %v", err)
		return "", err
	}
	log.Printf("Классификация успешна: %s", category)
	return category, nil
}
