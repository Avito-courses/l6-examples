package testify

import (
	"errors"
)

// GetUniqueElements возвращает уникальные элементы в случайном порядке
func GetUniqueElements(input []string) ([]string, error) {
	if len(input) == 0 {
		return nil, errors.New("empty input array")
	}

	// Создаем map для хранения уникальных элементов
	uniqueMap := make(map[string]bool)
	for _, item := range input {
		uniqueMap[item] = true
	}

	// Конвертируем map обратно в слайс
	result := make([]string, 0, len(uniqueMap))
	for item := range uniqueMap {
		result = append(result, item)
	}

	return result, nil
}
