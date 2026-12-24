package model

// Poetry 对应 tb_poetry 表
type Poetry struct {
	PoetryID int64  `json:"poetryId" db:"poetry_id"`
	Title    string `json:"title" db:"title"`
	Content  string `json:"content" db:"content"`
	Dynasty  string `json:"dynasty" db:"dynasty"`
	Author   string `json:"author" db:"author"`
	Tags     string `json:"tags" db:"tags"`
}
