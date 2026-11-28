package database

import (
    "context"
    "encoding/json"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
)

type Row struct {
    ID      string
    Payload json.RawMessage
}

type Store struct {
    pool *pgxpool.Pool
}

func Open(ctx context.Context, url string) (*Store, error) {
    pool, err := pgxpool.New(ctx, url)
    if err != nil {
        return nil, err
    }
    if err := pool.Ping(ctx); err != nil {
        pool.Close()
        return nil, err
    }
    return &Store{pool: pool}, nil
}

func (s *Store) Close() {
    s.pool.Close()
}

func (s *Store) InitSchema(ctx context.Context) error {
    _, err := s.pool.Exec(ctx, `
        CREATE TABLE IF NOT EXISTS messages (
            id TEXT PRIMARY KEY,
            payload JSONB NOT NULL,
            updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
        )`)
    return err
}

func (s *Store) Save(ctx context.Context, id string, payload json.RawMessage) error {
    _, err := s.pool.Exec(ctx, `
        INSERT INTO messages (id, payload, updated_at)
        VALUES ($1, $2, NOW())
        ON CONFLICT (id) DO UPDATE
        SET payload = EXCLUDED.payload, updated_at = NOW()`, id, []byte(payload))
    return err
}

func (s *Store) LoadAll(ctx context.Context) ([]Row, error) {
    rows, err := s.pool.Query(ctx, `SELECT id, payload FROM messages`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    result := make([]Row, 0)
    for rows.Next() {
        var row Row
        var payload []byte
        if err := rows.Scan(&row.ID, &payload); err != nil {
            return nil, err
        }
        row.Payload = append(json.RawMessage(nil), payload...)
        result = append(result, row)
    }
    if err := rows.Err(); err != nil && err != pgx.ErrNoRows {
        return nil, err
    }
    return result, nil
}

func (s *Store) Get(ctx context.Context, id string) (json.RawMessage, error) {
    var payload []byte
    err := s.pool.QueryRow(ctx, `SELECT payload FROM messages WHERE id=$1`, id).Scan(&payload)
    if err != nil {
        return nil, err
    }
    return json.RawMessage(payload), nil
}
