package main

import (
	"testing"
)

func TestCalculateRating(t *testing.T) {
	tests := []struct {
		name           string
		player         Player
		expectedRating float64
	}{
		{
			name:           "No misses",
			player:         NewPlayer("Player1", 10, 0, 4),
			expectedRating: 12.0,
		},
		{
			name:           "Normal case",
			player:         NewPlayer("Player2", 8, 2, 4),
			expectedRating: 5.0,
		},
		{
			name:           "Zero assists",
			player:         NewPlayer("Player3", 5, 1, 0),
			expectedRating: 5.0,
		},
		{
			name:           "All stats",
			player:         NewPlayer("Player4", 12, 3, 6),
			expectedRating: 5.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.player.Rating != tt.expectedRating {
				t.Errorf("Expected rating %.2f, got %.2f", tt.expectedRating, tt.player.Rating)
			}
		})
	}
}

func TestGoalsSort(t *testing.T) {
	players := []Player{
		NewPlayer("Alice", 10, 5, 3),
		NewPlayer("Bob", 15, 7, 2),
		NewPlayer("Charlie", 8, 2, 5),
		NewPlayer("David", 15, 1, 4), // same goals as Bob, but different name
	}

	sorted := goalsSort(players)

	// Ожидаем: сортировка по убыванию голов, при равенстве — по имени (по возрастанию)
	// Bob и David: 15 голов → сортируем по имени: Bob < David → Bob первым
	// Потом Alice (10), потом Charlie (8)

	expectedOrder := []string{"Bob", "David", "Alice", "Charlie"}

	for i, player := range sorted {
		if player.Name != expectedOrder[i] {
			t.Errorf("At position %d, expected %s, got %s", i, expectedOrder[i], player.Name)
		}
	}
}

func TestRatingSort(t *testing.T) {
	players := []Player{
		NewPlayer("Alice", 10, 2, 4),   // (10 + 2) / 2 = 6.0
		NewPlayer("Bob", 8, 1, 6),      // (8 + 3) / 1 = 11.0
		NewPlayer("Charlie", 5, 0, 10), // 5 + 5 = 10, no division → 10.0
		NewPlayer("David", 8, 1, 6),    // same as Bob
	}

	sorted := ratingSort(players)

	// Rating: Bob=11.0, David=11.0, Charlie=10.0, Alice=6.0
	// При равных рейтингах — по имени: David > Bob → Bob раньше
	// Charlie перед Alice

	expectedOrder := []string{"Bob", "David", "Charlie", "Alice"}

	for i, player := range sorted {
		if player.Name != expectedOrder[i] {
			t.Errorf("At position %d, expected %s, got %s", i, expectedOrder[i], player.Name)
		}
	}
}

func TestGMSort(t *testing.T) {
	players := []Player{
		NewPlayer("Alice", 10, 2, 0),  // 10 / 2 = 5.0
		NewPlayer("Bob", 8, 4, 0),     // 8 / 4 = 2.0
		NewPlayer("Charlie", 5, 0, 0), // 5 (no division)
		NewPlayer("David", 10, 2, 0),  // same as Alice
		NewPlayer("Eve", 0, 0, 0),     // 0
	}

	sorted := gmSort(players)

	// Сортировка по убыванию ratio:
	// Alice = 5.0, David = 5.0 → по имени: Alice < David → Alice первая
	// Charlie = 5 (но не делится) → ratio = 5.0 → тоже равен
	// Bob = 2.0, Eve = 0

	// При равных ratio — по имени (по возрастанию)

	// Ожидаем: Alice, Charlie, David, Bob, Eve
	// Почему Charlie после Alice? У него ratio = 5.0, как и у Alice.
	// Но имя "Charlie" > "Alice" → Alice раньше
	// "Charlie" < "David" → Charlie перед David

	expectedOrder := []string{"Alice", "Charlie", "David", "Bob", "Eve"}

	for i, player := range sorted {
		if player.Name != expectedOrder[i] {
			t.Errorf("At position %d, expected %s, got %s", i, expectedOrder[i], player.Name)
		}
	}
}
