package quotes_manual_mock_test

import (
	"testing"

	srv "l6-examples/mocks/quotes_generated_mock"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	quote1 = srv.Quote("Преждевременная оптимизация - корень всех зол")
	quote2 = srv.Quote("Если писать запросы капсом - бд выполнит их быстрее")
)

func TestQuoteService_Create(t *testing.T) {
	s := srv.NewQuoteService(MockRepository{})

	_, err := s.Create(quote1)

	assert.NoError(t, err)
}

func TestQuoteService_Create_Empty(t *testing.T) {
	s := srv.NewQuoteService(MockRepository{})

	_, err := s.Create("")

	assert.Error(t, err)
}

func TestQuoteService_Get(t *testing.T) {
	s := srv.NewQuoteService(MockRepository{})
	_, err := s.Create(quote2)
	require.NoError(t, err)

	q, err := s.Get(2)

	assert.NoError(t, err)
	assert.Equal(t, quote2, q)
}
