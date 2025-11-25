//go:generate mockgen -source=contract.go -destination=./mocks/repo_mock.go -package=mocks
package quotes_generated_mock

type Repository interface {
	Save(text Quote) (int, error)
	GetByID(id int) (Quote, error)
}
