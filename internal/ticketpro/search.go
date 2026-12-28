package ticketpro

import "sort"

func GroupSeatsByRow(seats []Seat) map[RowKey][]ParsedSeat {
	groups := make(map[RowKey][]ParsedSeat)

	for _, seat := range seats {
		if !seat.IsAvailable() {
			continue
		}

		seatAddress, err := ParserAddress(seat.Address)
		if err != nil {
			continue
		}

		rowKey := RowKey{
			Tribune: seatAddress.Tribune,
			Sector:  seatAddress.Sector,
			Row:     seatAddress.Row,
		}

		parsedSeat := ParsedSeat{
			Seat:    seat,
			Address: seatAddress,
		}

		groups[rowKey] = append(groups[rowKey], parsedSeat)
	}

	return groups
}

func FindAdjacentSeats(
	groups map[RowKey][]ParsedSeat,
	count int,
	index map[SeatAddress]SeatPosition,
	maxDistance float64,
) []SeatGroup {
	var seatGroup []SeatGroup

	if count <= 0 {
		return nil
	}

	for key, group := range groups {
		if len(group) < count {
			continue
		}

		sort.Slice(group, func(i, j int) bool {
			return group[i].Address.Number < group[j].Address.Number
		})

		for i := 0; i <= len(group)-count; i++ {
			isAdjacent := true
			window := group[i : i+count]

			for j := 1; j < len(window); j++ {
				if !IsPhysicallyAdjacent(
					window[j-1].Address,
					window[j].Address,
					index,
					maxDistance,
				) {
					isAdjacent = false
					break
				}
			}

			if !isAdjacent {
				continue
			}

			var totalPrice float64

			for _, seat := range window {
				totalPrice += seat.Seat.Price.Value
			}

			seatGroup = append(seatGroup, SeatGroup{
				RowKey:     key,
				Seats:      window,
				TotalPrice: totalPrice,
			})
		}
	}
	return seatGroup
}

func FilterByPrice(
	groups []SeatGroup,
	maxTotalPrice float64,
) []SeatGroup {
	seatGroup := make([]SeatGroup, 0, len(groups))
	for _, group := range groups {
		if group.TotalPrice <= maxTotalPrice {
			seatGroup = append(seatGroup, group)
		}
	}

	return seatGroup
}

func SortByPrice(groups []SeatGroup) {
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].TotalPrice < groups[j].TotalPrice
	})
}
