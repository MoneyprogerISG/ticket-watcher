package ticketpro

import "testing"

func TestFindAdjacentSeats(t *testing.T) {
	tests := []struct {
		name    string
		numbers []int
		count   int
		want    int
	}{
		{
			name:    "Exact match",
			numbers: []int{1, 2, 3},
			count:   3,
			want:    1,
		},
		{
			name:    "Empty group",
			numbers: []int{},
			count:   4,
			want:    0,
		},
		{
			name:    "Not enough seats",
			numbers: []int{1, 2},
			count:   3,
			want:    0,
		},
		{
			name:    "Gap between seats",
			numbers: []int{1, 2, 4},
			count:   3,
			want:    0,
		},
		{
			name:    "Unsorted seats",
			numbers: []int{3, 1, 2},
			count:   3,
			want:    1,
		},
		{
			name:    "Multiple combinations",
			numbers: []int{1, 2, 3, 4, 5},
			count:   3,
			want:    3,
		},
		{
			name:    "Separate combinations",
			numbers: []int{1, 2, 3, 7, 8, 9},
			count:   3,
			want:    2,
		},
		{
			name:    "Invalid count",
			numbers: []int{1, 2, 3, 7, 8, 9},
			count:   0,
			want:    0,
		},
		{
			name:    "Separate combinations",
			numbers: []int{1, 2, 5},
			count:   1,
			want:    3,
		},
		{
			name:    "Two seats",
			numbers: []int{1, 3},
			count:   2,
			want:    0,
		},
	}

	key := RowKey{
		Tribune: "A",
		Sector:  "C",
		Row:     2,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange — подготовка данных
			seats := make([]ParsedSeat, 0, len(tt.numbers))

			for _, number := range tt.numbers {
				seats = append(seats, ParsedSeat{
					Address: SeatAddress{
						Tribune: key.Tribune,
						Sector:  key.Sector,
						Row:     key.Row,
						Number:  number,
					},
					Seat: Seat{
						Price: Price{
							Value: 200,
						},
					},
				})
			}

			groups := map[RowKey][]ParsedSeat{
				key: seats,
			}

			// Act — вызов тестируемой функции
			result := FindAdjacentSeats(groups, tt.count)

			// Assert — проверка количества комбинаций
			if len(result) != tt.want {
				t.Fatalf(
					"expected %d groups, got %d",
					tt.want,
					len(result),
				)
			}

			for _, group := range result {
				if len(group.Seats) != tt.count {
					t.Errorf(
						"expected %d seats, got %d",
						tt.count,
						len(group.Seats),
					)
				}

				wantPrice := float64(tt.count) * 200

				if group.TotalPrice != wantPrice {
					t.Errorf(
						"expected price %.2f, got %.2f",
						wantPrice,
						group.TotalPrice,
					)
				}
			}
		})
	}
}
