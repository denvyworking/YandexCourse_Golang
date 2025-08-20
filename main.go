package main

import (
	"slices"
)

type Player struct {
	Name    string
	Goals   int
	Misses  int
	Assists int
	Rating  float64
}

func NewPlayer(name string, goals, misses, assists int) Player {
	player := Player{
		Name:    name,
		Goals:   goals,
		Misses:  misses,
		Assists: assists,
		Rating:  0.0,
	}
	player.calculateRating()
	return player
}

func (p *Player) calculateRating() {
	var rating float64
	rating = float64(p.Goals) + float64(p.Assists)/2
	if p.Misses != 0 {
		rating = rating / float64(p.Misses)
	}
	p.Rating = rating
}

func goalsSort(players []Player) []Player {
	copynes := make([]Player, len(players))
	copy(copynes, players)
	slices.SortFunc(copynes, func(a, b Player) int {
		switch {
		case a.Goals < b.Goals:
			return 1
		case a.Goals > b.Goals:
			return -1
		default:
			switch {
			case a.Name < b.Name:
				return -1
			case a.Name > b.Name:
				return 1
			default:
				return 0
			}
		}
	})
	return copynes
}
func ratingSort(players []Player) []Player {
	copynes := make([]Player, len(players))
	copy(copynes, players)
	slices.SortFunc(copynes, func(a, b Player) int {
		switch {
		case a.Rating < b.Rating:
			return 1
		case a.Rating > b.Rating:
			return -1
		default:
			switch {
			case a.Name < b.Name:
				return -1
			case a.Name > b.Name:
				return 1
			default:
				return 0
			}
		}
	})
	return copynes
}

func gmSort(players []Player) []Player {
	copynes := make([]Player, len(players))
	copy(copynes, players)

	slices.SortFunc(copynes, func(a, b Player) int {
		ratioA := float64(a.Goals)
		if a.Misses > 0 {
			ratioA = float64(a.Goals) / float64(a.Misses)
		}

		ratioB := float64(b.Goals)
		if b.Misses > 0 {
			ratioB = float64(b.Goals) / float64(b.Misses)
		}

		switch {
		case ratioA < ratioB:
			return 1
		case ratioA > ratioB:
			return -1
		default:
			switch {
			case a.Name < b.Name:
				return -1
			case a.Name > b.Name:
				return 1
			default:
				return 0
			}
		}
	})

	return copynes
}
