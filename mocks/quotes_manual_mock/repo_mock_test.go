package quotes_manual_mock_test

import (
	"math/rand"

	srv "l6-examples/mocks/quotes_generated_mock"
)

type MockRepository struct {
}

func (m MockRepository) Save(text srv.Quote) (int, error) {
	return rand.Int(), nil
}

func (m MockRepository) GetByID(id int) (srv.Quote, error) {
	switch id {
	case 1:
		return quote1, nil
	case 2:
		return quote2, nil
	}
	return "", nil
}
