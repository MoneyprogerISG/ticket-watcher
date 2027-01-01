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

const matchDateFormat = "02.01.2006, 15:04"

func formatStartupMessage(opts Options) string {
	return fmt.Sprintf(
		"🟢 Мониторинг запущен!\n\n"+
			"🏒 %s — %s\n"+
			"📅 %s\n"+
			"🎟 Количество соседних мест: %d\n"+
			"💰 Максимальная общая стоимость: %.2f BYN\n"+
			"🔄 Интервал проверки: %s с",
		opts.HomeTeam, opts.AwayTeam, opts.TargetDate.Format(matchDateFormat),
		opts.SeatCount, opts.MaxTotalPrice,
		strconv.FormatFloat(opts.Interval.Seconds(), 'f', -1, 64),
	)
}

func formatSalesMessage(
	match tickets.Match,
	groups []ticketpro.SeatGroup,
	opening, searchSucceeded bool,
) string {
	var message strings.Builder
	if opening {
		message.WriteString("🏒 Продажи открыты!")
	} else {
		message.WriteString("🎟 Появились подходящие места!")
	}
	fmt.Fprintf(&message, "\n\n%s — %s\n📅 %s\n\n",
		match.HomeTeam, match.AwayTeam, match.Date.Format(matchDateFormat),
	)
	if searchSucceeded {
		fmt.Fprintf(&message, "🎟 Найдено подходящих комбинаций: %d\n\n", len(groups))
	} else {
		message.WriteString("Пока не удалось проверить места.\n\n")
	}
	if len(groups) > 0 {
		message.WriteString("Лучшие варианты:\n")
	}
	for i, group := range groups[:min(3, len(groups))] {
		fmt.Fprintf(&message,
			"%d. Трибуна %s, сектор %s, ряд %d\n   Места: %s\n   Общая стоимость: %.2f BYN\n\n",
			i+1, group.RowKey.Tribune, group.RowKey.Sector, group.RowKey.Row,
			seatNumbers(group), group.TotalPrice,
		)
	}
	fmt.Fprintf(&message, "🔗 Купить билеты: %s", match.TicketURL)
	return message.String()
}
