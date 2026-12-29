package models

import (
	"database/sql"
	"time"
)

type Snippet struct {
	ID        int
	Title     string
	Content   string
	CreatedAt time.Time
	ExpiresAt time.Time
}

type SnippetModel struct {
	DB *sql.DB
}

func (m *SnippetModel) Insert(title string, content string, expires int) (int, error) {
	stmt := `INSERT INTO snippets (title, content, created, expires) VALUES ($1, $2, now(), now() + make_interval(days => $3)) RETURNING id`

	var id int

	err := m.DB.QueryRow(stmt, title, content, expires).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (m *SnippetModel) GetByID(id int) (Snippet, error) {
	stmt := `SELECT * FROM snippets WHERE id=$1 AND expires > now()`
	var snippet Snippet

	err := m.DB.QueryRow(stmt, id).Scan(&snippet.ID, &snippet.Title, &snippet.Content, &snippet.CreatedAt, &snippet.ExpiresAt)
	if err != nil {
		return Snippet{}, err
	}

	return snippet, nil
}

func (m *SnippetModel) GetRecent() ([]Snippet, error) {
	stmt := `SELECT id, title, content, created, expires FROM snippets WHERE expires > now() ORDER BY id DESC LIMIT 10`
	var snippetArr []Snippet

	rows, err := m.DB.Query(stmt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var s Snippet
		err := rows.Scan(&s.ID, &s.Title, &s.Content, &s.CreatedAt, &s.ExpiresAt)
		if err != nil {
			return nil, err
		}
		snippetArr = append(snippetArr, s)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return snippetArr, nil
}
