package handler

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/rainbrookx/rain-poetry/internal/dto"
	"github.com/rainbrookx/rain-poetry/internal/model"
)

// HandleSearchPoetries GET /api/poetries?title=静夜思&author=李白&limit=20&offset=0
func HandleSearchPoetries(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			dto.Fail(w, "method not allowed")
			return
		}

		// 解析查询参数
		q := r.URL.Query()
		qTitle := q.Get("title")
		qAuthor := q.Get("author")

		limit := 20
		offset := 0
		if v := q.Get("limit"); v != "" {
			if n, err := parsePositiveInt(v); err == nil {
				limit = n
			}
		}
		if v := q.Get("offset"); v != "" {
			if n, err := parseNonNegativeInt(v); err == nil {
				offset = n
			}
		}

		// 防止一次拉取过多
		if limit > 100 {
			limit = 100
		}

		poetries, err := queryPoetries(db, qTitle, qAuthor, limit, offset)
		if err != nil {
			log.Printf("query poetries error: %v", err)
			dto.Fail(w, "query failed")
			return
		}

		dto.Success(w, map[string]any{
			"list":   poetries,
			"limit":  limit,
			"offset": offset,
		})
	}
}

func parsePositiveInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid positive int: %s", s)
	}
	return n, nil
}

func parseNonNegativeInt(s string) (int, error) {
	var n int
	_, err := fmt.Sscanf(s, "%d", &n)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid non-negative int: %s", s)
	}
	return n, nil
}

// queryPoetries 按标题、作者条件查询诗词列表
// qTitle / qAuthor 为空时表示该条件不参与过滤
func queryPoetries(db *sql.DB, qTitle, qAuthor string, limit, offset int) ([]model.Poetry, error) {
	// 动态拼接 WHERE 条件，参数全部走占位符，防注入
	where := "WHERE 1=1"
	args := make([]any, 0, 4)

	if qTitle != "" {
		where += " AND title LIKE ?"
		args = append(args, "%"+qTitle+"%")
	}
	if qAuthor != "" {
		where += " AND author LIKE ?"
		args = append(args, "%"+qAuthor+"%")
	}

	query := `SELECT poetry_id, title, content, dynasty, author, author_id, tags
	          FROM poetries ` + where + `
	          ORDER BY poetry_id
	          LIMIT ? OFFSET ?`

	args = append(args, limit, offset)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err = rows.Close()
		if err != nil {

		}
	}(rows)

	poetries := make([]model.Poetry, 0)
	for rows.Next() {
		var p model.Poetry
		if err := rows.Scan(
			&p.PoetryID,
			&p.Title,
			&p.Content,
			&p.Dynasty,
			&p.Author,
			&p.AuthorID,
			&p.Tags,
		); err != nil {
			return nil, err
		}
		poetries = append(poetries, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return poetries, nil
}
