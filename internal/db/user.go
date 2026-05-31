package db

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gofrs/uuid/v5"
	"github.com/pauliusluksys/first-project/internal/db/models"
)

func UserGet(ctx context.Context, db *sql.DB, userUUID uuid.UUID) (*models.User, error) {
	const query = `
		SELECT
			user_uuid,
			name,
			email,
			created_at
		FROM user
		WHERE user_uuid = $1
	`

	rows, err := db.QueryContext(ctx, query, userUUID)
	if err != nil {
		return nil, fmt.Errorf("getting user: %w", err)
	}
	defer rows.Close()

	users := make([]models.User, 0)
	for rows.Next() {
		var user models.User
		if err := rows.Scan(
			&user.UUID,
			&user.Name,
			&user.Email,
			&user.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning row: %w", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	if len(users) == 0 {
		return nil, nil
	}

	return &users[0], nil
}
