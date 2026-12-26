package ticketpro

import (
	"fmt"
	"strconv"
	"strings"
)

func ParserAddress(address string) (SeatAddress, error) {
	var result SeatAddress

	parts := strings.Split(address, ",")
	if len(parts) != 4 {
		return SeatAddress{}, fmt.Errorf("invalid address: %q", address)
	}
	for _, part := range parts {
		before, after, found := strings.Cut(part, ":")
		if !found {
			return SeatAddress{}, fmt.Errorf("invalid address part: %q", part)
		}
		before = strings.TrimSpace(before)
		after = strings.TrimSpace(after)

		switch before {
		case "Трибуна":
			result.Tribune = after
		case "Сектор":
			result.Sector = after
		case "Ряд":
			row, err := strconv.Atoi(after)
			if err != nil {
				return SeatAddress{}, fmt.Errorf("parser row: %w", err)
			}

			result.Row = row

		case "Место":
			number, err := strconv.Atoi(after)
			if err != nil {
				return SeatAddress{}, fmt.Errorf("parser number: %w", err)
			}
			result.Number = number
		default:
			return SeatAddress{}, fmt.Errorf("unknown field: %q", before)
		}

	}

	if result.Tribune == "" ||
		result.Sector == "" ||
		result.Row <= 0 ||
		result.Number <= 0 {
		return SeatAddress{}, fmt.Errorf("invalid seat address: %q", address)
	}
	return result, nil
}
