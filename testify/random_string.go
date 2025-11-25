package testify

import (
	"math/rand"
	"time"
)

const letters = "abcdefghijklmnopqrstuvwxyz"

// GenerateRandomString генерирует случайную строку из латинских букв
func GenerateRandomString(length int) string {
	if length <= 0 {
		return ""
	}
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))

	result := make([]byte, length)

	for i := range result {
		result[i] = letters[rnd.Intn(len(letters))]
	}

	return string(result)
}
