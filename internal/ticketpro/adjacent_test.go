package ticketpro

import "testing"

func makeTestSeat(
	tribune, sector string,
	row, number int,
	price float64,
) ParsedSeat {
	return ParsedSeat{
		Seat: Seat{
			Status: "AVAILABLE",
			Price: Price{
				Value:        price,
				CurrencyCode: "BYN",
			},
		},
		Address: SeatAddress{
			Tribune: tribune,
			Sector:  sector,
			Row:     row,
			Number:  number,
		},
	}
}

func TestFindAdjacentSeats(t *testing.T) {
	tests := []struct {
		name    string
		numbers []int
		x       []float64
		count   int
		want    int
	}{
		{
			"three adjacent seats",
			[]int{1, 2, 3},
			[]float64{10, 22, 34},
			3, 1,
		},
		{
			"four adjacent seats",
			[]int{1, 2, 3, 4},
			[]float64{10, 22, 34, 46},
			3, 2,
		},
		{
			"unsorted seats",
			[]int{3, 1, 2},
			[]float64{34, 10, 22},
			3, 1,
		},
		{
			"missing seat number",
			[]int{1, 2, 4},
			[]float64{10, 22, 46},
			3, 0,
		},
		{
			"not enough seats",
			[]int{1, 2},
			[]float64{10, 22},
			3, 0,
		},
		{
			"physical gap between seats",
			[]int{1, 2, 3},
			[]float64{10, 22, 80},
			3, 0,
		},
		{
			"distance equals limit",
			[]int{1, 2, 3},
			[]float64{10, 28, 46},
			3, 1,
		},
		{
			"distance exceeds limit",
			[]int{1, 2, 3},
			[]float64{10, 29, 41},
			3, 0,
		},
		{
			"two separate groups",
			[]int{1, 2, 3, 7, 8, 9},
			[]float64{10, 22, 34, 82, 94, 106},
			3, 2,
		},
		{
			"empty seats",
			nil,
			nil,
			3, 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := RowKey{
				Tribune: "A",
				Sector:  "H",
				Row:     5,
			}

			groups := make(map[RowKey][]ParsedSeat)
			index := make(map[SeatAddress]SeatPosition)

			for i, number := range tt.numbers {
				seat := makeTestSeat("A", "H", 5, number, 100)

				groups[key] = append(groups[key], seat)

				index[seat.Address] = SeatPosition{
					X: tt.x[i],
					Y: 100,
				}
			}

			got := FindAdjacentSeats(
				groups,
				tt.count,
				index,
				18,
			)

			if len(got) != tt.want {
				t.Fatalf(
					"got %d groups, want %d",
					len(got),
					tt.want,
				)
			}

			for _, group := range got {
				if len(group.Seats) != tt.count {
					t.Errorf(
						"got %d seats, want %d",
						len(group.Seats),
						tt.count,
					)
				}

				wantPrice := float64(tt.count) * 100

				if group.TotalPrice != wantPrice {
					t.Errorf(
						"got price %.2f, want %.2f",
						group.TotalPrice,
						wantPrice,
					)
				}

				if group.RowKey != key {
					t.Errorf("incorrect row key: %+v", group.RowKey)
				}

				for i := 1; i < len(group.Seats); i++ {
					prev := group.Seats[i-1].Address.Number
					curr := group.Seats[i].Address.Number

					if curr != prev+1 {
						t.Errorf(
							"seats are not consecutive: %d, %d",
							prev,
							curr,
						)
					}
				}
			}
		})
	}
}

func TestFindAdjacentSeats_DifferentRows(t *testing.T) {
	groups := make(map[RowKey][]ParsedSeat)
	index := make(map[SeatAddress]SeatPosition)

	for i := 1; i <= 3; i++ {
		seat := makeTestSeat("A", "H", i, i, 100)

		key := RowKey{
			Tribune: "A",
			Sector:  "H",
			Row:     i,
		}

		groups[key] = append(groups[key], seat)

		index[seat.Address] = SeatPosition{
			X: float64(i * 12),
			Y: 100,
		}
	}

	got := FindAdjacentSeats(groups, 3, index, 18)

	if len(got) != 0 {
		t.Error("seats from different rows must not be grouped")
	}
}

func TestFindAdjacentSeats_MissingPosition(t *testing.T) {
	key := RowKey{
		Tribune: "A",
		Sector:  "H",
		Row:     5,
	}

	first := makeTestSeat("A", "H", 5, 1, 100)
	second := makeTestSeat("A", "H", 5, 2, 100)
	third := makeTestSeat("A", "H", 5, 3, 100)

	groups := map[RowKey][]ParsedSeat{
		key: {first, second, third},
	}

	index := map[SeatAddress]SeatPosition{
		first.Address:  {X: 10, Y: 100},
		second.Address: {X: 22, Y: 100},
	}

	got := FindAdjacentSeats(groups, 3, index, 18)

	if len(got) != 0 {
		t.Error("group with missing seat position must be rejected")
	}
}
