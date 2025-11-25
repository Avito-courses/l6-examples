package quotes_generated_mock

import "errors"

type Quote string

type QuoteService struct {
	repo Repository
}

func NewQuoteService(repo Repository) *QuoteService {
	return &QuoteService{repo: repo}
}

// Create — сохраняет цитату и возвращает ID.
func (s *QuoteService) Create(text Quote) (int, error) {
	if len(text) == 0 {
		return 0, errors.New("empty quote")
	}
	return s.repo.Save(text)
}

// Get — возвращает цитату по ID.
func (s *QuoteService) Get(id int) (Quote, error) {
	return s.repo.GetByID(id)
}
