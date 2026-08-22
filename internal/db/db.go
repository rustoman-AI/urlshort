package db

import (
	"database/sql"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type URL struct {
	Code      string `json:"code"`
	URL       string `json:"url"`
	CreatedAt string `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func New(path string) (*Store, error) {
	database, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}

	_, err = database.Exec(`
		CREATE TABLE IF NOT EXISTS urls (
			code TEXT PRIMARY KEY,
			url TEXT NOT NULL,
			created_at TEXT NOT NULL
		)
	`)
	if err != nil {
		return nil, err
	}

	return &Store{db: database}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Save(code, url string) (*URL, error) {
	createdAt := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec("INSERT INTO urls (code, url, created_at) VALUES (?, ?, ?)", code, url, createdAt)
	if err != nil {
		return nil, err
	}
	return &URL{Code: code, URL: url, CreatedAt: createdAt}, nil
}

func (s *Store) Get(code string) (*URL, error) {
	row := s.db.QueryRow("SELECT code, url, created_at FROM urls WHERE code = ?", code)
	var u URL
	err := row.Scan(&u.Code, &u.URL, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) List() ([]URL, error) {
	rows, err := s.db.Query("SELECT code, url, created_at FROM urls ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var urls []URL
	for rows.Next() {
		var u URL
		if err := rows.Scan(&u.Code, &u.URL, &u.CreatedAt); err != nil {
			return nil, err
		}
		urls = append(urls, u)
	}
	return urls, nil
}

func (s *Store) Delete(code string) error {
	result, err := s.db.Exec("DELETE FROM urls WHERE code = ?", code)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
