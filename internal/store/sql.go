package store

import (
	"context"
	"database/sql"
	"errors"

	"api-test/internal/model"
)

type SQLStore struct{ DB *sql.DB }

func NewSQLStore(db *sql.DB) *SQLStore { return &SQLStore{DB: db} }

func (s *SQLStore) Create(ctx context.Context, title string) (model.Task, error) {
	res, err := s.DB.ExecContext(ctx, `INSERT INTO tasks(title, done) VALUES(?, 0)`, title)
	if err != nil {
		return model.Task{}, err
	}
	id, _ := res.LastInsertId()
	return model.Task{ID: id, Title: title, Done: false}, nil
}

func (s *SQLStore) List(ctx context.Context) ([]model.Task, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id, title, done FROM tasks ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []model.Task{}
	for rows.Next() {
		var t model.Task
		var done int
		if err := rows.Scan(&t.ID, &t.Title, &done); err != nil {
			return nil, err
		}
		t.Done = done == 1
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *SQLStore) Get(ctx context.Context, id int64) (model.Task, bool, error) {
	var t model.Task
	var done int
	err := s.DB.QueryRowContext(ctx, `SELECT id, title, done FROM tasks WHERE id=?`, id).
		Scan(&t.ID, &t.Title, &done)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Task{}, false, nil
	}
	if err != nil {
		return model.Task{}, false, err
	}
	t.Done = done == 1
	return t, true, nil
}

func (s *SQLStore) Update(ctx context.Context, id int64, title string, done bool) (model.Task, bool, error) {
	res, err := s.DB.ExecContext(ctx, `UPDATE tasks SET title=?, done=? WHERE id=?`,
		title, boolToInt(done), id)
	if err != nil {
		return model.Task{}, false, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.Task{}, false, nil
	}
	return s.Get(ctx, id)
}

func (s *SQLStore) Delete(ctx context.Context, id int64) (bool, error) {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM tasks WHERE id=?`, id)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
