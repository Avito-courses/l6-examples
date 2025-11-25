//go:build integration

package integration_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/suite"

	repository "l6-examples/integration"
)

type UserRepositoryTestSuite struct {
	suite.Suite
	conn   *pgx.Conn
	repo   *repository.PgUserRepository
	userID int64
}

func (s *UserRepositoryTestSuite) SetupSuite() {
	err := godotenv.Load("../.env")
	s.Require().NoError(err)

	connString := getConnectionString()
	s.conn, err = pgx.Connect(context.Background(), connString)
	s.Require().NoError(err)

	s.repo = repository.NewPgUserRepository(s.conn)
}

func (s *UserRepositoryTestSuite) TearDownSuite() {
	_ = s.conn.Close(context.Background())
}

func (s *UserRepositoryTestSuite) SetupTest() {
	ctx := context.Background()

	err := s.conn.QueryRow(
		ctx,
		`INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id`,
		"John Doe",
		"john@example.com",
	).Scan(&s.userID)
	s.Require().NoError(err)
}

func (s *UserRepositoryTestSuite) TearDownTest() {
	ctx := context.Background()

	_, err := s.conn.Exec(
		ctx,
		`DELETE FROM users WHERE id = $1`,
		s.userID,
	)
	s.Require().NoError(err)
}

func (s *UserRepositoryTestSuite) TestGetByID() {
	ctx := context.Background()

	user, err := s.repo.GetByID(ctx, int64(s.userID))

	s.Require().NoError(err)
	s.Equal(s.userID, user.ID)
	s.Equal("John Doe", user.Name)
	s.Equal("john@example.com", user.Email)
}

func TestUserRepositoryTestSuite(t *testing.T) {
	suite.Run(t, new(UserRepositoryTestSuite))
}

func getConnectionString() string {
	host := os.Getenv("POSTGRES_HOST")
	port := os.Getenv("POSTGRES_PORT")
	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbname := os.Getenv("POSTGRES_DB")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, password, host, port, dbname)
}
