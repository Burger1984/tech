package database

// GetSpecialistsByCategory возвращает список ID пользователей, ответственных за категорию.
func GetSpecialistsByCategory(category, tableName string) ([]string, error) {
	query := "SELECT id_numeric FROM " + tableName + " WHERE responsibility = $1"
	rows, err := DB.Query(query, category) // используйте ваш глобальный объект БД
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
