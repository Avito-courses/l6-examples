package quotes

type PostgresRepository struct {
	// настоящая реализация репозитория
}

func (r PostgresRepository) Save(text Quote) (int, error) {
	return 0, nil
}

func (r PostgresRepository) GetByID(id int) (Quote, error) {
	return Quote(""), nil
}

func NewRepository() PostgresRepository {
	return PostgresRepository{}
}
