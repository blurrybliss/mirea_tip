package notes

import (
	"context"
	"database/sql"
	"errors"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Repo struct {
	db       *sql.DB
	stmtIns  *sql.Stmt
	stmtGet  *sql.Stmt
	stmtList *sql.Stmt
}

func NewRepo(db *sql.DB) (*Repo, error) {
	r := &Repo{db: db}

	var err error
	r.stmtIns, err = db.PrepareContext(context.Background(),
		`INSERT INTO notes (title, content) VALUES ($1, $2) RETURNING id, created_at, updated_at`)
	if err != nil {
		return nil, err
	}

	r.stmtGet, err = db.PrepareContext(context.Background(),
		`SELECT id, title, content, created_at, updated_at FROM notes WHERE id = $1`)
	if err != nil {
		return nil, err
	}

	r.stmtList, err = db.PrepareContext(context.Background(),
		`SELECT id, title, content, created_at, updated_at FROM notes ORDER BY created_at DESC, id DESC LIMIT $1 OFFSET $2`)
	if err != nil {
		return nil, err
	}

	return r, nil
}

func (r *Repo) Close() error {
	if r.stmtIns != nil {
		r.stmtIns.Close()
	}
	if r.stmtGet != nil {
		r.stmtGet.Close()
	}
	if r.stmtList != nil {
		r.stmtList.Close()
	}
	return nil
}

func (r *Repo) Create(ctx context.Context, in NoteCreate) (Note, error) {
	var n Note
	err := r.stmtIns.QueryRowContext(ctx, in.Title, in.Content).
		Scan(&n.ID, &n.CreatedAt, &n.UpdatedAt)
	n.Title = in.Title
	n.Content = in.Content
	return n, err
}

func (r *Repo) Get(ctx context.Context, id int64) (Note, error) {
	var n Note
	err := r.stmtGet.QueryRowContext(ctx, id).
		Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	return n, err
}

func (r *Repo) List(ctx context.Context, limit, offset int) ([]Note, error) {
	rows, err := r.stmtList.QueryContext(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *Repo) Update(ctx context.Context, id int64, in NoteUpdate) (Note, error) {
	query := `UPDATE notes SET updated_at = NOW()`
	args := []any{}
	argNum := 1

	if in.Title != nil {
		query += `, title = $` + string(rune('0'+argNum))
		args = append(args, *in.Title)
		argNum++
	}
	if in.Content != nil {
		query += `, content = $` + string(rune('0'+argNum))
		args = append(args, *in.Content)
		argNum++
	}

	query += ` WHERE id = $` + string(rune('0'+argNum)) + ` RETURNING id, title, content, created_at, updated_at`
	args = append(args, id)

	var n Note
	err := r.db.QueryRowContext(ctx, query, args...).
		Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	return n, err
}

func (r *Repo) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM notes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	count, _ := res.RowsAffected()
	if count == 0 {
		return ErrNotFound
	}
	return nil
}

// ListKeyset - keyset pagination (better for large offsets)
func (r *Repo) ListKeyset(ctx context.Context, limit int, cursorCreated *time.Time, cursorID *int64) ([]Note, error) {
	query := `SELECT id, title, content, created_at, updated_at FROM notes`
	args := []any{}

	if cursorCreated != nil && cursorID != nil {
		query += ` WHERE (created_at, id) < ($1, $2)`
		args = append(args, *cursorCreated, *cursorID)
	}

	query += ` ORDER BY created_at DESC, id DESC LIMIT $` + string(rune('0'+len(args)+1))
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// GetBatch - fetch multiple notes by IDs (N+1 prevention)
func (r *Repo) GetBatch(ctx context.Context, ids []int64) ([]Note, error) {
	if len(ids) == 0 {
		return []Note{}, nil
	}

	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "$" + string(rune('1'+i))
		args[i] = id
	}

	query := `SELECT id, title, content, created_at, updated_at FROM notes WHERE id IN (` +
		join(placeholders, ",") + `) ORDER BY created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt, &n.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func join(elems []string, sep string) string {
	if len(elems) == 0 {
		return ""
	}
	result := elems[0]
	for _, e := range elems[1:] {
		result += sep + e
	}
	return result
}

var ErrNotFound = errors.New("note not found")