// database/reminders.go
package database

import (
	"database/sql"
	"time"
)

type ReminderRecord struct {
	ID               int
	PostID           string
	SpecialistUserID string
	SenderUserID     string
	Category         string
	OriginalPostID   string
	SentAt           time.Time
	RemindedAt       *time.Time
	Resolved         bool
}

// SaveReminder сохраняет запись о пересланном сообщении.
func SaveReminder(postID, specialistID, senderID, category, originalPostID string) error {
	query := `INSERT INTO reminders (post_id, specialist_user_id, sender_user_id, category, original_post_id, sent_at, resolved)
	          VALUES ($1, $2, $3, $4, $5, NOW(), false)`
	_, err := DB.Exec(query, postID, specialistID, senderID, category, originalPostID)
	return err
}

// GetReminderByOriginalPostID возвращает запись по ID исходного сообщения.
func GetReminderByOriginalPostID(originalPostID string) (*ReminderRecord, error) {
	query := `SELECT id, post_id, specialist_user_id, sender_user_id, category, original_post_id, sent_at, reminded_at, resolved
	          FROM reminders
	          WHERE original_post_id = $1`
	row := DB.QueryRow(query, originalPostID)
	var r ReminderRecord
	var remindedAt sql.NullTime
	err := row.Scan(&r.ID, &r.PostID, &r.SpecialistUserID, &r.SenderUserID, &r.Category, &r.OriginalPostID, &r.SentAt, &remindedAt, &r.Resolved)
	if err != nil {
		return nil, err
	}
	if remindedAt.Valid {
		r.RemindedAt = &remindedAt.Time
	}
	return &r, nil
}

// MarkResolved обновляет запись как resolved по post_id (сообщения, отправленного специалисту).
func MarkResolved(postID string) error {
	query := `UPDATE reminders SET resolved = true WHERE post_id = $1`
	_, err := DB.Exec(query, postID)
	return err
}

// GetUnresolvedReminders возвращает записи, которым нужно отправить напоминание.
func GetUnresolvedReminders() ([]ReminderRecord, error) {
	query := `SELECT id, post_id, specialist_user_id, sender_user_id, category, original_post_id, sent_at, reminded_at, resolved
	          FROM reminders
	          WHERE resolved = false
	            AND reminded_at IS NULL
	            AND sent_at < NOW() - INTERVAL '1 minute'`
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []ReminderRecord
	for rows.Next() {
		var r ReminderRecord
		var remindedAt sql.NullTime
		err := rows.Scan(&r.ID, &r.PostID, &r.SpecialistUserID, &r.SenderUserID, &r.Category, &r.OriginalPostID, &r.SentAt, &remindedAt, &r.Resolved)
		if err != nil {
			return nil, err
		}
		if remindedAt.Valid {
			r.RemindedAt = &remindedAt.Time
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

// MarkReminded обновляет reminded_at.
func MarkReminded(id int) error {
	query := `UPDATE reminders SET reminded_at = NOW() WHERE id = $1`
	_, err := DB.Exec(query, id)
	return err
}
