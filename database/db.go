package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sql.DB

// InitDB подключается к существующей PostgreSQL БД
func InitDB(dataSourcePath string) error {
	var err error
	DB, err = sql.Open("pgx", dataSourcePath)
	if err != nil {
		return err
	}
	if err = DB.Ping(); err != nil {
		return err
	}
	log.Println("Подключение к PostgreSQL установлено")
	return nil
}

// IsOurUser проверяет, помечен ли пользователь как is_our = true

func IsOurUser(userID string, tableName_Our string) bool {
	var isOur bool
	query := fmt.Sprintf("SELECT is_our FROM %s WHERE id_numeric = $1", tableName_Our)
	err := DB.QueryRow(query, userID).Scan(&isOur)
	if err == sql.ErrNoRows {
		return false // записи нет → не наш
	}
	if err != nil {
		log.Printf("Ошибка запроса к БД для userID %s: %v", userID, err)
		return false // при сбое тоже считаем "не наш" (или можно вернуть ошибку, но сигнатура не позволяет)
	}
	return isOur
}

// database/db.go

// GetSpecialistIDByCategory возвращает user_id специалиста для данной категории.
func GetSpecialistIDByCategory(category string, tableName_Category string) (string, error) {
	var userID string
	query := fmt.Sprintf("SELECT id_numeric FROM %s WHERE responsibility = $1 LIMIT 1", tableName_Category)
	err := DB.QueryRow(query, category).Scan(&userID)
	if err != nil {
		return "", fmt.Errorf("специалист для категории %s не найден: %w", category, err)
	}
	return userID, nil
}
