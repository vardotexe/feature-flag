package db

import (
	"context"
	"feature-flag/models"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

// FeatureStore holds the database connection and provides methods for feature flag operations
type FeatureStore struct {
	db *pgx.Conn
}

// NewFeatureStore creates a new FeatureStore with the given database connection
func NewFeatureStore(db *pgx.Conn) *FeatureStore {
	return &FeatureStore{db: db}
}

// NewPostgresConnection creates a new PostgreSQL connection
func NewPostgresConnection(ctx context.Context, url string) (*pgx.Conn, error) {
	db, err := pgx.Connect(ctx, url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		return nil, err
	}

	return db, nil
}

// Create inserts a new feature flag into the database
func (s *FeatureStore) Create(ctx context.Context, input models.FeatureFlag) (*models.FeatureFlag, error) {
	const insertQuery = `
		INSERT INTO features (name, status, allowed_users, percentage)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, status, allowed_users, percentage, created_at`

	row := s.db.QueryRow(ctx, insertQuery, input.Name, input.Status, input.AllowedUsers, input.Percentage)
	return scan(row)
}

// Update modifies an existing feature flag in the database
func (s *FeatureStore) Update(ctx context.Context, input models.FeatureFlag) (*models.FeatureFlag, error) {
	const updateQuery = `
		UPDATE features
		SET name = $2, status = $3, allowed_users = $4, percentage = $5
		WHERE id = $1
		RETURNING id, name, status, allowed_users, percentage, created_at`

	row := s.db.QueryRow(ctx, updateQuery, input.ID, input.Name, input.Status, input.AllowedUsers, input.Percentage)
	return scan(row)
}

// scan is a helper method to scan a row into a FeatureFlag struct
func scan(row pgx.Row) (*models.FeatureFlag, error) {
	var flag models.FeatureFlag
	if err := row.Scan(&flag.ID, &flag.Name, &flag.Status, &flag.AllowedUsers, &flag.Percentage, &flag.CreatedAt); err != nil {
		return nil, fmt.Errorf("failed to scan feature flag: %w", err)
	}
	return &flag, nil
}
