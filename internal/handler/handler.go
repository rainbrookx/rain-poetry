package handler

import (
	"database/sql"
	"log"
	"net/http"
	"strings"

	"github.com/rainbrookx/rain-poetry/internal/dto"
	"github.com/rainbrookx/rain-poetry/internal/model"
	"github.com/rainbrookx/rain-poetry/internal/util/utildocx"
	"github.com/rainbrookx/rain-poetry/internal/util/utilreq"
)

// HandleSearchPoetry GET /api/poetry?title=静夜思&author=李白&limit=20&offset=0
func HandleSearchPoetry(db *sql.DB) http.HandlerFunc {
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
			if n, err := utilreq.ParsePositiveInt(v); err == nil {
				limit = n
			}
		}
		if v := q.Get("offset"); v != "" {
			if n, err := utilreq.ParseNonNegativeInt(v); err == nil {
				offset = n
			}
		}

		// 防止一次拉取过多
		if limit > 100 {
			limit = 100
		}

		poetryList, totalCount, err := queryPoetrySearch(db, qTitle, qAuthor, limit, offset)
		if err != nil {
			log.Printf("query poetry list error: %v", err)
			dto.Fail(w, "query failed")
			return
		}

		dto.Success(w, map[string]any{
			"list":       poetryList,
			"limit":      limit,
			"offset":     offset,
			"totalCount": totalCount,
		})
	}
}

// HandleGenBySelected /api/gen-by-selected
func HandleGenBySelected(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error

		dtoReq, docxConfig, err := utilreq.ParseGenBySelected(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		var poetryList []model.Poetry
		if dtoReq.IDList != nil {
			// 防止一次拉取过多
			if len(dtoReq.IDList) > 100 {
				dtoReq.IDList = dtoReq.IDList[:100]
			}

			poetryList, err = queryPoetryByIDList(db, dtoReq.IDList)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}

		err = utildocx.GenPoetryDocx(&poetryList, &docxConfig, w)
		if err != nil {
			log.Println(err)
		}
	}
}

// HandleGenQuick /api/gen-quick
func HandleGenQuick(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err, docxConfig, poetryList, done := handleGenQuick1(w, r, db)
		if done {
			return
		}

		if err != nil {
			log.Println(err)
		}

		err = utildocx.GenPoetryDocx(&poetryList, &docxConfig, w)
		if err != nil {
			log.Println(err)
		}
	}
}

func handleGenQuick1(w http.ResponseWriter, r *http.Request, db *sql.DB) (error, utildocx.DocxConfig, []model.Poetry, bool) {
	var err error

	dtoReq, docxConfig, err := utilreq.ParseGenQuick(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return nil, utildocx.DocxConfig{}, nil, true
	}

	// 防止一次拉取过多
	if dtoReq.Limit > 100 {
		dtoReq.Limit = 100
	}

	var poetryList []model.Poetry
	poetryList, err = queryPoetryByMinID(db, dtoReq.MinID, dtoReq.Limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return nil, utildocx.DocxConfig{}, nil, true
	}
	return err, docxConfig, poetryList, false
}

// HandleGenQuickPreview /api/gen-quick-preview
func HandleGenQuickPreview(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err, _, poetryList, done := handleGenQuick1(w, r, db)
		if done {
			return
		}

		if err != nil {
			log.Println(err)
		}

		dto.Success(w, poetryList)
	}
}

// queryPoetrySearch 按标题、作者条件分页查询诗词列表，并返回符合条件的总数
// qTitle / qAuthor 为空时表示该条件不参与过滤
// 返回值：当前页数据、过滤后总数、错误
func queryPoetrySearch(db *sql.DB, qTitle, qAuthor string, limit, offset int) ([]model.Poetry, int64, error) {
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
	countQuery := `SELECT COUNT(*) FROM tb_poetry ` + where
	if err := db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// 2) 再查当前页数据
	query := `SELECT poetry_id, title, content, dynasty, author, tags
	          FROM tb_poetry ` + where + `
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

	poetryList := make([]model.Poetry, 0)
	poetryList, err = rowsScanToPoetryList(rows)
	if err != nil {
		return nil, 0, err
	}

	return poetryList, total, nil
}

// queryPoetryByIDList 通过查询 ID 列表查询
func queryPoetryByIDList(db *sql.DB, ids []int64) ([]model.Poetry, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	where := "WHERE 1=1 "

	// 生成占位符：?, ?, ?
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}

	where += "AND poetry_id IN (" + strings.Join(placeholders, ",") + ")"

	query := `SELECT poetry_id, title, content, dynasty, author, tags
	          FROM tb_poetry
	          ` + where + ` ORDER BY poetry_id`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		_ = rows.Close()
	}(rows)

	return rowsScanToPoetryList(rows)
}

func queryPoetryByMinID(db *sql.DB, minID, Limit int64) ([]model.Poetry, error) {
	query := `SELECT poetry_id, title, content, dynasty, author, tags
	          FROM tb_poetry
	          WHERE poetry_id >= ? ORDER BY poetry_id LIMIT ?`

	rows, err := db.Query(query, minID, Limit)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		_ = rows.Close()
	}(rows)

	return rowsScanToPoetryList(rows)
}

func rowsScanToPoetryList(rows *sql.Rows) ([]model.Poetry, error) {
	poetryList := make([]model.Poetry, 0)
	for rows.Next() {
		var p model.Poetry
		if err := rows.Scan(
			&p.PoetryID,
			&p.Title,
			&p.Content,
			&p.Dynasty,
			&p.Author,
			&p.Tags,
		); err != nil {
			return nil, err
		}
		poetryList = append(poetryList, p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return poetryList, nil
}
