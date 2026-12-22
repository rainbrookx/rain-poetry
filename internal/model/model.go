package model

// Author 对应 authors 表
type Author struct {
	AuthorID   int64  `json:"authorId" db:"author_id"`
	AuthorName string `json:"authorName" db:"author_name"`
	Dynasty    string `json:"dynasty" db:"dynasty"`
}

// Poetry 对应 poetries 表
type Poetry struct {
	PoetryID int64  `json:"poetryId" db:"poetry_id"`
	Title    string `json:"title" db:"title"`
	Content  string `json:"content" db:"content"`
	Dynasty  string `json:"dynasty" db:"dynasty"`
	Author   string `json:"author" db:"author"`
	AuthorID int64  `json:"authorId" db:"author_id"`
	Tags     string `json:"tags" db:"tags"`
}
