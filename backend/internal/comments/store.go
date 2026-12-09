package comments

import (
	"context"
	"database/sql"
	"time"
)

type store struct{ db *sql.DB }

func (s *store) list(ctx context.Context, id int64) ([]comment, error) {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT 1 FROM posts WHERE id=?`, id).Scan(&exists); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,post_id,body,created_at FROM comments WHERE post_id=? ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []comment{}
	for rows.Next() {
		var c comment
		if err = rows.Scan(&c.ID, &c.PostID, &c.Body, &c.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, c)
	}
	return result, rows.Err()
}
func (s *store) create(ctx context.Context, id int64, body, requestID string) (comment, error) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.ExecContext(ctx, `INSERT INTO comments (post_id,body,created_at,request_id) SELECT id,?,?,? FROM posts WHERE id=? ON CONFLICT(request_id) DO NOTHING`, body, now, requestID, id)
	if err != nil {
		return comment{}, err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return comment{}, err
	}
	if count == 0 {
		var existing comment
		err = s.db.QueryRowContext(ctx, `SELECT id,post_id,body,created_at FROM comments WHERE request_id=?`, requestID).Scan(&existing.ID, &existing.PostID, &existing.Body, &existing.CreatedAt)
		if err != nil {
			return comment{}, err
		}
		if existing.PostID != id || existing.Body != body {
			return comment{}, errRequestConflict
		}
		return existing, nil
	}
	commentID, err := result.LastInsertId()
	if err != nil {
		return comment{}, err
	}
	return comment{ID: commentID, PostID: id, Body: body, CreatedAt: now}, nil
}
