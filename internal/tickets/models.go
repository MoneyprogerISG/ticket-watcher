package tickets

import "time"

type Match struct {
	HomeTeam  string
	AwayTeam  string
	Date      time.Time
	TicketURL string
	EventID   string
	SalesOpen bool
}
