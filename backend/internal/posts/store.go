package posts

import (
	"context"
	"database/sql"
	"time"
)

type store struct{ db *sql.DB }

func (s *store) list(ctx context.Context) ([]post, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,title,body,created_at,updated_at FROM posts ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []post{}
	for rows.Next() {
		var p post
		if err = rows.Scan(&p.ID, &p.Title, &p.Body, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		result = append(result, p)
	}
	return result, rows.Err()
}
func (s *store) get(ctx context.Context, id int64) (post, error) {
	var p post
	err := s.db.QueryRowContext(ctx, `SELECT id,title,body,created_at,updated_at FROM posts WHERE id=?`, id).Scan(&p.ID, &p.Title, &p.Body, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}
func (s *store) create(ctx context.Context, v postInput) (post, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.ExecContext(ctx, `INSERT INTO posts(title,body,created_at,updated_at) VALUES(?,?,?,?)`, v.Title, v.Body, now, now)
	if err != nil {
		return post{}, err
	}
	id, err := result.LastInsertId()
	return post{ID: id, Title: v.Title, Body: v.Body, CreatedAt: now, UpdatedAt: now}, err
}
func (s *store) update(ctx context.Context, id int64, v postInput) error {
	result, err := s.db.ExecContext(ctx, `UPDATE posts SET title=?,body=?,updated_at=? WHERE id=?`, v.Title, v.Body, time.Now().UTC().Format(time.RFC3339Nano), id)
	return checkAffected(result, err)
}
func (s *store) delete(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM posts WHERE id=?`, id)
	return checkAffected(result, err)
}
func checkAffected(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return sql.ErrNoRows
	}
	return nil
}
