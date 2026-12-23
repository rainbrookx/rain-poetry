package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type DB struct {
	DB *sql.DB
}

func New(path string) (*DB, error) {
	dsn := fmt.Sprintf("%s", path)

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	// SQLite 写入建议单连接，避免锁冲突
	db.SetMaxOpenConns(1)

	if err = db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return &DB{db}, nil
}

func (d *DB) Close() error {
	return d.DB.Close()
}

// Exec 执行 INSERT / UPDATE / DELETE / CREATE 等语句
func (d *DB) Exec(query string, args ...any) (sql.Result, error) {
	return d.DB.Exec(query, args...)
}

// Query 查询多行
func (d *DB) Query(query string, args ...any) (*sql.Rows, error) {
	return d.DB.Query(query, args...)
}

// QueryRow 查询单行
func (d *DB) QueryRow(query string, args ...any) *sql.Row {
	return d.DB.QueryRow(query, args...)
}

// Begin 开启事务
func (d *DB) Begin() (*sql.Tx, error) {
	return d.DB.Begin()
}
