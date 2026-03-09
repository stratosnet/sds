package rows

import (
	"database/sql"
	"errors"
)

// convert sql response to map
func ToMaps(rows *sql.Rows) ([]map[string]any, error) {

	if rows == nil {
		return []map[string]any{}, errors.New("query no results")
	}

	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return []map[string]any{}, err
	}
	count := len(columns)
	tableData := make([]map[string]any, 0)
	values := make([]any, count)
	valuePointer := make([]any, count)
	for rows.Next() {
		for i := 0; i < count; i++ {
			valuePointer[i] = &values[i]
		}
		_ = rows.Scan(valuePointer...)
		entry := make(map[string]any)
		for i, col := range columns {
			var v any
			val := values[i]
			b, ok := val.([]byte)
			if ok {
				v = string(b)
			} else {
				v = val
			}
			entry[col] = v
		}
		tableData = append(tableData, entry)
	}
	return tableData, nil
}
