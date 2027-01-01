package tickets

import (
	"testing"
	"time"
)

func TestFindTargetMatch(t *testing.T) {
	date := time.Date(
		2027, 2, 22, 19, 0, 0, 0,
		time.FixedZone("Minsk", 3*60*60),
	)

	matches := []Match{
		{
			HomeTeam: "Локомотив",
			AwayTeam: "Динамо-Минск",
			Date:     date,
		},
		{
			HomeTeam: "Динамо-Минск",
			AwayTeam: "СКА",
			Date:     date,
		},
		{
			HomeTeam:  "Динамо-Минск",
			AwayTeam:  "Локомотив",
			Date:      date,
			EventID:   "49679",
			SalesOpen: true,
		},
	}

	tests := []struct {
		name      string
		homeTeam  string
		awayTeam  string
		date      time.Time
		wantFound bool
	}{
		{
			"target match",
			"Динамо-Минск",
			"Локомотив",
			date,
			true,
		},
		{
			"case insensitive",
			"динамо-минск",
			"локомотив",
			date,
			true,
		},
		{
			"wrong date",
			"Динамо-Минск",
			"Локомотив",
			date.Add(24 * time.Hour),
			false,
		},
		{
			"wrong time",
			"Динамо-Минск",
			"Локомотив",
			date.Add(time.Hour),
			false,
		},
		{
			"wrong away team",
			"Динамо-Минск",
			"Спартак",
			date,
			false,
		},
		{
			"wrong home team",
			"СКА",
			"Локомотив",
			date,
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match, found := FindTargetMatch(
				matches,
				tt.homeTeam,
				tt.awayTeam,
				tt.date,
			)

			if found != tt.wantFound {
				t.Fatalf(
					"found = %v, want %v",
					found,
					tt.wantFound,
				)
			}

			if found && match.EventID != "49679" {
				t.Errorf("wrong match selected: %+v", match)
			}
		})
	}
}

func TestFindTargetMatch_Empty(t *testing.T) {
	_, found := FindTargetMatch(
		nil,
		"Динамо-Минск",
		"Локомотив",
		time.Now(),
	)

	if found {
		t.Error("match should not be found")
	}
}
