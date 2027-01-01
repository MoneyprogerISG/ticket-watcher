package ticketpro

import "testing"

func TestFilterByPrice(t *testing.T) {
	tests := []struct {
		name   string
		budget float64
		want   int
	}{
		{"all groups affordable", 1500, 4},
		{"exact budget", 1200, 3},
		{"limited budget", 900, 2},
		{"only cheapest group", 600, 1},
		{"nothing affordable", 599, 0},
		{"zero budget", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			groups := []SeatGroup{
				{TotalPrice: 600},
				{TotalPrice: 900},
				{TotalPrice: 1200},
				{TotalPrice: 1500},
			}

			got := FilterByPrice(groups, tt.budget)

			if len(got) != tt.want {
				t.Fatalf(
					"got %d groups, want %d",
					len(got),
					tt.want,
				)
			}

			for _, group := range got {
				if group.TotalPrice > tt.budget {
					t.Errorf(
						"price %.2f exceeds budget %.2f",
						group.TotalPrice,
						tt.budget,
					)
				}
			}
		})
	}
}

func TestSortByPrice(t *testing.T) {
	groups := []SeatGroup{
		{TotalPrice: 1200},
		{TotalPrice: 600},
		{TotalPrice: 1500},
		{TotalPrice: 900},
	}

	SortByPrice(groups)

	want := []float64{600, 900, 1200, 1500}

	for i, group := range groups {
		if group.TotalPrice != want[i] {
			t.Errorf(
				"index %d: got %.2f, want %.2f",
				i,
				group.TotalPrice,
				want[i],
			)
		}
	}
}

func TestFilterByPrice_Empty(t *testing.T) {
	got := FilterByPrice(nil, 1200)

	if len(got) != 0 {
		t.Error("expected empty result")
	}
}

func TestSortByPrice_Empty(t *testing.T) {
	SortByPrice(nil)
}
