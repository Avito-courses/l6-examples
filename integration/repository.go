package integration

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type PgUserRepository struct {
	conn *pgx.Conn
}

func NewPgUserRepository(conn *pgx.Conn) *PgUserRepository {
	return &PgUserRepository{conn: conn}
}

func (r *PgUserRepository) GetByID(ctx context.Context, id int64) (*User, error) {
	var user User

	err := r.conn.QueryRow(
		ctx,
		`SELECT id, name, email FROM users WHERE id = $1`,
		id,
	).Scan(&user.ID, &user.Name, &user.Email)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
