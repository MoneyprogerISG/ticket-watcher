package tickets

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

func ParserMatches(html string, year int) ([]Match, error) {
	var matches []Match

	doc, err := goquery.NewDocumentFromReader(
		strings.NewReader(html),
	)
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	items := doc.Find(".match-item")

	for i := 0; i < items.Length(); i++ {
		s := items.Eq(i)

		day := strings.TrimSpace(s.Find(".match-day").Text())
		month := strings.TrimSpace(s.Find(".match-month").Text())
		matchTime := strings.TrimSpace(s.Find(".match-times").Text())
		title := strings.TrimSpace(s.Find(".match-title").Text())

		homeTeam, awayTeam, found := strings.Cut(title, "—")
		if !found {
			return nil, fmt.Errorf("invalid match title: %q", title)
		}

		homeTeam = strings.TrimSpace(homeTeam)
		awayTeam = strings.TrimSpace(awayTeam)

		date, err := ParseMatchDate(day, month, matchTime, year)
		if err != nil {
			return nil, fmt.Errorf("parse match date: %w", err)
		}

		link, _ := s.Attr("href")
		link = strings.TrimSpace(link)

		if link == "" {
			link, _ = s.Find(".tickets-w_t").Attr("data-w_t")
			link = strings.TrimSpace(link)
		}

		salesOpen := link != ""

		var eventID string

		if salesOpen {
			eventID, err = ParseEventID(link)
			if err != nil {
				return nil, fmt.Errorf("parser event ID: %w", err)
			}
		}

		match := Match{
			HomeTeam:  homeTeam,
			AwayTeam:  awayTeam,
			Date:      date,
			TicketURL: link,
			EventID:   eventID,
			SalesOpen: salesOpen,
		}

		matches = append(matches, match)
	}

	return matches, nil
}

func ParseEventID(ticketURL string) (string, error) {
	ticketURL = strings.TrimSpace(ticketURL)

	if ticketURL == "" {
		return "", fmt.Errorf("empty URL")
	}

	u, err := url.Parse(ticketURL)
	if err != nil {
		return "", fmt.Errorf("parse ticket URL: %w", err)
	}

	if u.Scheme != "https" || u.Host != "widget.ticketpro.by" {
		return "", fmt.Errorf("incorrect scheme or host")
	}

	if !strings.HasPrefix(u.Path, "/event/") {
		return "", fmt.Errorf("invalid event path: %q", u.Path)
	}

	eventID := strings.TrimPrefix(u.Path, "/event/")

	id, err := strconv.Atoi(eventID)
	if err != nil {
		return "", fmt.Errorf("invalid event ID: %w", err)
	}

	if id <= 0 {
		return "", fmt.Errorf("event ID must be positive")
	}

	return eventID, nil
}

func ParseMatchDate(
	day, month, matchTime string,
	year int,
) (time.Time, error) {
	dayNumber, err := strconv.Atoi(day)
	if err != nil {
		return time.Time{}, fmt.Errorf("parser day: %w", err)
	}

	monthName, _, _ := strings.Cut(month, ",")
	monthName = strings.TrimSpace(monthName)

	months := map[string]time.Month{
		"янв": time.January,
		"фев": time.February,
		"мар": time.March,
		"апр": time.April,
		"май": time.May,
		"июн": time.June,
		"июл": time.July,
		"авг": time.August,
		"сен": time.September,
		"окт": time.October,
		"ноя": time.November,
		"дек": time.December,
	}

	monthNumber, ok := months[monthName]
	if !ok {
		return time.Time{}, fmt.Errorf("not found month")
	}

	parsedTime, err := time.Parse("15:04", matchTime)
	if err != nil {
		return time.Time{}, fmt.Errorf("parser time: %w", err)
	}

	loc, err := time.LoadLocation("Europe/Minsk")
	if err != nil {
		return time.Time{}, err
	}

	date := time.Date(
		year,
		monthNumber,
		dayNumber,
		parsedTime.Hour(),
		parsedTime.Minute(),
		0,
		0,
		loc,
	)

	if date.Day() != dayNumber ||
		date.Month() != monthNumber ||
		date.Year() != year {
		return time.Time{}, fmt.Errorf("invalid match date")
	}

	return date, nil
}
