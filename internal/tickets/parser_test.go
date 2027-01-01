package tickets

import (
	"strings"
	"testing"
	"time"
)

func TestParseEventID(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		want    string
		wantErr bool
	}{
		{
			"valid URL",
			"https://widget.ticketpro.by/event/49679?widget_id=3",
			"49679",
			false,
		},
		{
			"without query",
			"https://widget.ticketpro.by/event/49679",
			"49679",
			false,
		},
		{"empty URL", "", "", true},
		{"invalid URL", "invalid", "", true},
		{
			"wrong host",
			"https://example.com/event/49679",
			"",
			true,
		},
		{
			"wrong scheme",
			"http://widget.ticketpro.by/event/49679",
			"",
			true,
		},
		{
			"missing event ID",
			"https://widget.ticketpro.by/event/",
			"",
			true,
		},
		{
			"invalid event ID",
			"https://widget.ticketpro.by/event/abc",
			"",
			true,
		},
		{
			"negative event ID",
			"https://widget.ticketpro.by/event/-123",
			"",
			true,
		},
		{
			"zero event ID",
			"https://widget.ticketpro.by/event/0",
			"",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseEventID(tt.url)

			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseMatchDate(t *testing.T) {
	tests := []struct {
		name    string
		day     string
		month   string
		hour    string
		wantErr string
	}{
		{"valid date", "22", "фев", "19:00", ""},
		{"month with weekday", "22", "фев, понедельник", "19:00", ""},
		{"month with spaces", "22", " фев ", "19:00", ""},
		{"invalid day", "abc", "фев", "19:00", "parser day"},
		{"invalid month", "22", "unknown", "19:00", "not found month"},
		{"invalid time", "22", "фев", "25:00", "parser time"},
		{"empty time", "22", "фев", "", "parser time"},
		{"invalid February day", "30", "фев", "19:00", "invalid match date"},
		{"non-leap year", "29", "фев", "19:00", "invalid match date"},
		{"zero day", "0", "фев", "19:00", "invalid match date"},
		{"negative day", "-1", "фев", "19:00", "invalid match date"},
		{"day overflow", "32", "фев", "19:00", "invalid match date"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMatchDate(
				tt.day,
				tt.month,
				tt.hour,
				2027,
			)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error: %s", tt.wantErr)
				}

				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("got error %q, want %q", err, tt.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			want := time.Date(
				2027, 2, 22, 19, 0, 0, 0,
				time.FixedZone("Minsk", 3*60*60),
			)

			if !got.Equal(want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestParserMatches(t *testing.T) {
	html := `
	<div class="match-item">
		<div class="match-day">22</div>
		<div class="match-month">фев, понедельник</div>
		<div class="match-times">19:00</div>
		<div class="match-title">Динамо-Минск — Локомотив</div>
		<button class="tickets-w_t" data-w_t=""></button>
	</div>

	<div class="match-item">
		<div class="match-day">26</div>
		<div class="match-month">янв, вторник</div>
		<div class="match-times">19:00</div>
		<div class="match-title">Динамо-Минск — СКА</div>
		<button class="tickets-w_t"
			data-w_t="https://widget.ticketpro.by/event/49679?widget_id=3">
		</button>
	</div>
	`

	matches, err := ParserMatches(html, 2027)
	if err != nil {
		t.Fatalf("parse matches: %v", err)
	}

	if len(matches) != 2 {
		t.Fatalf("got %d matches, want 2", len(matches))
	}

	first := matches[0]

	if first.HomeTeam != "Динамо-Минск" {
		t.Errorf("incorrect home team: %s", first.HomeTeam)
	}

	if first.AwayTeam != "Локомотив" {
		t.Errorf("incorrect away team: %s", first.AwayTeam)
	}

	if first.SalesOpen {
		t.Error("sales should be closed")
	}

	if first.EventID != "" {
		t.Error("event ID should be empty")
	}

	second := matches[1]

	if !second.SalesOpen {
		t.Error("sales should be open")
	}

	if second.EventID != "49679" {
		t.Errorf("incorrect event ID: %s", second.EventID)
	}

	if second.TicketURL != "https://widget.ticketpro.by/event/49679?widget_id=3" {
		t.Errorf("incorrect ticket URL: %s", second.TicketURL)
	}
}

func TestParserMatches_Empty(t *testing.T) {
	matches, err := ParserMatches("<html></html>", 2027)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(matches) != 0 {
		t.Errorf("expected no matches, got %d", len(matches))
	}
}

func TestParserMatches_InvalidEventID(t *testing.T) {
	html := `
	<div class="match-item">
		<div class="match-day">22</div>
		<div class="match-month">фев, понедельник</div>
		<div class="match-times">19:00</div>
		<div class="match-title">Динамо-Минск — Локомотив</div>
		<button class="tickets-w_t"
			data-w_t="https://widget.ticketpro.by/event/abc">
		</button>
	</div>
	`

	_, err := ParserMatches(html, 2027)
	if err == nil {
		t.Fatal("expected invalid event ID error")
	}

	if strings.Contains(err.Error(), "not found month") {
		t.Fatalf("unexpected month parsing error: %v", err)
	}
}
