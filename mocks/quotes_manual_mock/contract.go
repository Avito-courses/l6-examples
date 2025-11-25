package quotes_manual_mock

type Repository interface {
	Save(text Quote) (int, error)
	GetByID(id int) (Quote, error)
}
