package monitor

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/MoneyprogerISG/ticket-watcher/internal/ticketpro"
	"github.com/MoneyprogerISG/ticket-watcher/internal/tickets"
)

func seatNumbers(group ticketpro.SeatGroup) string {
	numbers := make([]string, 0, len(group.Seats))

	for _, seat := range group.Seats {
		numbers = append(numbers, strconv.Itoa(seat.Address.Number))
	}

	return strings.Join(numbers, ", ")
}

func formatSeatsMessage(
	match tickets.Match,
	group ticketpro.SeatGroup,
) string {
	return fmt.Sprintf(
		"🎟 Найдены %d соседних места!\n\n"+
			"🏒 %s — %s\n"+
			"📅 %s\n\n"+
			"Трибуна: %s\n"+
			"Сектор: %s\n"+
			"Ряд: %d\n"+
			"Места: %s\n\n"+
			"💰 Общая стоимость: %.2f BYN\n\n"+
			"🔗 %s",
		len(group.Seats),
		match.HomeTeam,
		match.AwayTeam,
		match.Date.Format("02.01.2006 15:04"),
		group.RowKey.Tribune,
		group.RowKey.Sector,
		group.RowKey.Row,
		seatNumbers(group),
		group.TotalPrice,
		match.TicketURL,
	)
}

func groupKey(
	eventID string,
	group ticketpro.SeatGroup,
) string {
	return fmt.Sprintf(
		"%s:%s:%s:%d:%s",
		eventID,
		group.RowKey.Tribune,
		group.RowKey.Sector,
		group.RowKey.Row,
		seatNumbers(group),
	)
}
