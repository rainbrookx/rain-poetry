package handler

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/rainbrookx/rain-poetry/internal/dto"
	"github.com/rainbrookx/rain-poetry/internal/model"
	"github.com/rainbrookx/rain-poetry/internal/util"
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

		poetries, totalCount, err := queryPoetriesSearch(db, qTitle, qAuthor, limit, offset)
		if err != nil {
			log.Printf("query poetries error: %v", err)
			dto.Fail(w, "query failed")
			return
		}

		dto.Success(w, map[string]any{
			"list":       poetries,
			"limit":      limit,
			"offset":     offset,
			"totalCount": totalCount,
		})
	}
}

// HandleGenBySelected POST /api/gen-by-selected
func HandleGenBySelected(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		poetries, err := queryPoetriesByIDs(db, []int64{5, 2, 3, 4, 1})

		margin := 2.0
		docxConfig := util.DocxConfig{
			MarginTop:        margin,
			MarginBottom:     margin,
			MarginLeft:       margin,
			MarginRight:      margin,
			ColumnCount:      2,
			EnablePageNumber: 1,
		}

		err = util.GenPoetryDocx(&poetries, &docxConfig, w)
		if err != nil {
			log.Fatal(err)
		}
	}
}

// HandleGenQuick POST /api/gen-quick
func HandleGenQuick() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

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

// queryPoetriesSearch 按标题、作者条件分页查询诗词列表，并返回符合条件的总数
// qTitle / qAuthor 为空时表示该条件不参与过滤
// 返回值：当前页数据、过滤后总数、错误
func queryPoetriesSearch(db *sql.DB, qTitle, qAuthor string, limit, offset int) ([]model.Poetry, int64, error) {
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

	// 1) 先查总数（同一个 WHERE，不带 LIMIT/OFFSET）
	var total int64
	countQuery := `SELECT COUNT(*) FROM poetries ` + where
	if err := db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// 2) 再查当前页数据
	query := `SELECT poetry_id, title, content, dynasty, author, author_id, tags
	          FROM poetries ` + where + `
	          ORDER BY poetry_id
	          LIMIT ? OFFSET ?`

	// 注意：复制一份 args 再 append，避免影响后续可能的复用
	dataArgs := make([]any, 0, len(args)+2)
	dataArgs = append(dataArgs, args...)
	dataArgs = append(dataArgs, limit, offset)

	rows, err := db.Query(query, dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer func(rows *sql.Rows) {
		err = rows.Close()
		if err != nil {
			log.Println(err.Error())
		}
	}(rows)

	poetries := make([]model.Poetry, 0)
	poetries, err = rowsScanToPoetries(rows)
	if err != nil {
		return nil, 0, err
	}

	return poetries, total, nil
}

// queryPoetriesByIDs 通过查询 ID 列表查询
func queryPoetriesByIDs(db *sql.DB, ids []int64) ([]model.Poetry, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	// 生成占位符：?, ?, ?
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	query := `SELECT poetry_id, title, content, dynasty, author, author_id, tags
	          FROM poetries
	          WHERE poetry_id IN (` + strings.Join(placeholders, ",") + `)`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		_ = rows.Close()
	}(rows)

	return rowsScanToPoetries(rows)
}

func rowsScanToPoetries(rows *sql.Rows) ([]model.Poetry, error) {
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
