package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/course-go/delegato/internal/prompt"
	"github.com/jackc/pgx/v5/pgxpool"
)

const ComponentName = "database"

const promptTableInitSQL = `
CREATE TABLE IF NOT EXISTS prompts(
	id SERIAL PRIMARY KEY,
	request TEXT NOT NULL,
	reply TEXT NOT NULL,
	created_at TIMESTAMP DEFAULT current_timestamp
);
`

var (
	ErrDatabaseParametersNotSet = errors.New("database connection parameters not set")
	ErrRepositoryDisabled       = errors.New("repository disabled")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository() (r Repository, err error) {
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST")
	table := os.Getenv("DB_TABLE")

	if user == "" || password == "" || host == "" || table != "" {
		return Repository{}, ErrDatabaseParametersNotSet
	}

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s/%s",
		user, password, host, table,
	)

	db, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		slog.Error("failed initializing database client",
			"error", err.Error(),
		)

		return Repository{}, fmt.Errorf("failed initializing database client: %w", err)
	}

	_, err = db.Exec(context.Background(), promptTableInitSQL)
	if err != nil {
		slog.Error("failed initializing database scheme",
			"error", err.Error(),
		)

		return Repository{}, fmt.Errorf("failed initializing database scheme: %w", err)
	}

	return Repository{
		db: db,
	}, nil
}

func (r *Repository) RecordPrompt(ctx context.Context, prompt prompt.Prompt) error {
	if r.db == nil {
		return ErrRepositoryDisabled
	}

	_, err := r.db.Exec(ctx,
		"INSERT INTO prompts(request, reply) VALUES ($1, $2)",
		prompt.Request.Text,
		prompt.Reply.Text,
	)
	if err != nil {
		err = fmt.Errorf("failed inserting prompt into database: %w", err)
		slog.Error("failed recording prompt",
			"error", err.Error(),
		)
	}

	return nil
}
