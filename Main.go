package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/mattermost/mattermost-server/v6/model"

	"tech-support-bot4.0/calendar"
	"tech-support-bot4.0/database"
	"tech-support-bot4.0/handler"
)

func main() {
	// --- 1. Настройки окружения ---
	if err := godotenv.Load(); err != nil {
		log.Println("Не удалось найти .env, читаю системные переменные")
	}

	// Подключение к БД
	pgConnString := os.Getenv("DATABASE_URL")
	if pgConnString == "" {
		log.Fatal("DATABASE_URL не задан")
	}
	if err := database.InitDB(pgConnString); err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}

	// Инициализация Google Calendar
	if err := calendar.InitCalendar(); err != nil {
		log.Fatalf("Ошибка инициализации Google Calendar: %v", err)
	}

	// Клиент Mattermost
	serverURL := os.Getenv("MATTERMOST_URL")
	botToken := os.Getenv("BOT_TOKEN")
	if serverURL == "" || botToken == "" {
		log.Fatal("MATTERMOST_URL или BOT_TOKEN не заданы")
	}

	client := model.NewAPIv4Client(serverURL)
	client.SetToken(botToken)

	botUser, _, err := client.GetMe("")
	if err != nil {
		log.Fatalf("Не удалось авторизоваться: %v", err)
	}
	log.Printf("Бот '%s' авторизован", botUser.Username)

	// --- 2. WebSocket соединение ---
	wsURL := strings.Replace(serverURL, "http", "ws", 1)
	wsClient, err := model.NewWebSocketClient4(wsURL, client.AuthToken)
	if err != nil {
		log.Fatalf("Ошибка подключения WebSocket: %v", err)
	}
	defer wsClient.Close()

	wsClient.Listen()
	log.Println("WebSocket соединение установлено")

	// --- 3. Запуск фонового сервиса напоминаний ---
	handler.StartReminderChecker(botUser.Id, client)

	// --- 4. Обработка сигналов завершения ---
	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	log.Println("Тех-бот запущен. Ожидание сообщений... (Ctrl+C для выхода)")

	// --- 5. Основной цикл событий ---
	for {
		select {
		case event := <-wsClient.EventChannel:
			switch event.EventType() {
			case model.WebsocketEventPosted:
				// Обработка новых сообщений
				postData := event.GetData()["post"]
				postStr, ok := postData.(string)
				if !ok {
					log.Printf("Ошибка: post не строка, а %T", postData)
					continue
				}
				var post model.Post
				if err := json.Unmarshal([]byte(postStr), &post); err != nil {
					log.Printf("Ошибка парсинга сообщения: %v", err)
					continue
				}
				handler.HandlePost(&post, botUser.Id, client)

			case model.WebsocketEventReactionAdded:
				// Обработка добавления реакции
				reactionData := event.GetData()["reaction"]
				reaction, err := parseReaction(reactionData)
				if err != nil {
					log.Printf("Ошибка парсинга реакции: %v", err)
					continue
				}
				handler.HandleReactionEvent(reaction, botUser.Id, client)
			}

		case <-done:
			log.Println("Завершение работы...")
			return
		}
	}
}

// parseReaction преобразует данные из события WebSocket в модель Reaction.
func parseReaction(data interface{}) (*model.Reaction, error) {
	var reactionStr string
	switch v := data.(type) {
	case string:
		reactionStr = v
	case map[string]interface{}:
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		reactionStr = string(b)
	default:
		return nil, nil
	}

	var reaction model.Reaction
	if err := json.Unmarshal([]byte(reactionStr), &reaction); err != nil {
		return nil, err
	}
	return &reaction, nil
}
