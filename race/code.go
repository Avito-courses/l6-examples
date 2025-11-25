package race

type Counter struct {
	Value int
}

// Increment увеличивает счётчик на 1
func (c *Counter) Increment() {
	c.Value++ // ❌ Нестабильная операция, гонка данных
}
