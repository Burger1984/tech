// calendar/calendar.go
package calendar

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

var service *calendar.Service

// InitCalendar инициализирует клиент Google Calendar из Service Account JSON.
// Путь к файлу берётся из переменной окружения GOOGLE_CALENDAR_CREDENTIALS.
func InitCalendar() error {
	credsFile := os.Getenv("GOOGLE_CALENDAR_CREDENTIALS")
	if credsFile == "" {
		return fmt.Errorf("переменная окружения GOOGLE_CALENDAR_CREDENTIALS не задана")
	}

	// Читаем файл с credentials
	b, err := os.ReadFile(credsFile)
	if err != nil {
		return fmt.Errorf("не удалось прочитать файл %s: %v", credsFile, err)
	}

	// Создаём JWT-конфиг для Service Account (используем email-адрес сервисного аккаунта)
	config, err := google.JWTConfigFromJSON(b, calendar.CalendarReadonlyScope)
	if err != nil {
		return fmt.Errorf("ошибка парсинга JWT: %v", err)
	}

	client := config.Client(context.Background())
	service, err = calendar.NewService(context.Background(), option.WithHTTPClient(client))
	if err != nil {
		return fmt.Errorf("ошибка создания Google Calendar сервиса: %v", err)
	}

	log.Println("Google Calendar инициализирован успешно")
	return nil
}

// IsBusy проверяет, есть ли занятые интервалы в календаре пользователя на сегодня.
func IsBusy(email string) (bool, error) {
	if service == nil {
		if err := InitCalendar(); err != nil {
			return false, err
		}
	}

	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	end := start.Add(24 * time.Hour)

	req := &calendar.FreeBusyRequest{
		TimeMin: start.Format(time.RFC3339),
		TimeMax: end.Format(time.RFC3339),
		Items: []*calendar.FreeBusyRequestItem{
			{Id: email},
		},
	}

	freebusy, err := service.Freebusy.Query(req).Do()
	if err != nil {
		return false, fmt.Errorf("ошибка запроса FreeBusy для %s: %v", email, err)
	}

	cal, ok := freebusy.Calendars[email]
	if !ok {
		return false, fmt.Errorf("календарь для %s не найден", email)
	}

	return len(cal.Busy) > 0, nil
}
