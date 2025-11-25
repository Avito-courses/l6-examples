package testing_package_test

import (
	"testing"

	add "l6-examples/testing_package"
)

func TestAdd(t *testing.T) {
	result := add.Add(2, 3)

	expected := 5
	if result != expected {
		t.Errorf("Add(2, 3) = %d; ожидалось %d", result, expected)
		//t.Fatalf("Add(2, 3) = %d; ожидалось %d", result, expected)
	}

	t.Log("Тест сложения завершен")
}

func TestAdd_TableDriven(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{"positive numbers", 2, 3, 5},
		{"negative numbers", -1, -1, -2},
		{"mixed signs", 5, -3, 2},
		{"zero case", 0, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := add.Add(tt.a, tt.b); got != tt.want {
				t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
