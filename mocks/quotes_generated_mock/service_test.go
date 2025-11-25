package quotes_generated_mock_test

import (
	"l6-examples/mocks/quotes_generated_mock/mocks"
	"testing"

	srv "l6-examples/mocks/quotes_generated_mock"

	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

var (
	quote1 = srv.Quote("Преждевременная оптимизация - корень всех зол")
	quote2 = srv.Quote("Если писать запросы капсом - бд выполнит их быстрее")
)

func TestQuoteService_Create(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockRepository(ctrl)
	s := srv.NewQuoteService(mockRepo)
	mockRepo.EXPECT().Save(quote1).Return(1, nil)

	id, err := s.Create(quote1)

	assert.NoError(t, err)
	assert.Equal(t, 1, id)
}

func TestQuoteService_Create_Empty(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockRepository(ctrl)
	s := srv.NewQuoteService(mockRepo)

	_, err := s.Create("")

	assert.Error(t, err)
}

func TestQuoteService_Create_RepoError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockRepository(ctrl)
	s := srv.NewQuoteService(mockRepo)
	mockRepo.EXPECT().Save(gomock.Any()).Return(0, assert.AnError)

	id, err := s.Create("aaa")

	assert.Error(t, err)
	assert.Equal(t, 0, id)
}

func TestQuoteService_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockRepo := mocks.NewMockRepository(ctrl)
	s := srv.NewQuoteService(mockRepo)
	mockRepo.EXPECT().GetByID(2).Return(quote2, nil)

	q, err := s.Get(2)

	assert.NoError(t, err)
	assert.Equal(t, quote2, q)
}

func TestQuoteService_Get_Error(t *testing.T) {
	// TODO
}
