package monitor

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/MoneyprogerISG/ticket-watcher/internal/ticketpro"
	"github.com/MoneyprogerISG/ticket-watcher/internal/tickets"
)

type Notifier interface {
	SendMessage(ctx context.Context, text string) error
}

type Options struct {
	HomeTeam      string
	AwayTeam      string
	TargetDate    time.Time
	Interval      time.Duration
	SeatCount     int
	MaxTotalPrice float64
	MaxDistance   float64
}

type Monitor struct {
	ticketsClient   *tickets.Client
	ticketproClient *ticketpro.Client

	homeTeam       string
	awayTeam       string
	targetDate     time.Time
	interval       time.Duration
	seatCount      int
	maxTotalPrice  float64
	maxDistance    float64
	positionCache  map[string]map[ticketpro.SeatAddress]ticketpro.SeatPosition
	notifier       Notifier
	salesNotified  bool
	notifiedGroups map[string]struct{}
}

func NewMonitor(
	ticketsClient *tickets.Client,
	ticketproClient *ticketpro.Client,
	notifier Notifier,
	opts Options,
) *Monitor {
	return &Monitor{
		ticketsClient:   ticketsClient,
		ticketproClient: ticketproClient,
		notifier:        notifier,

		homeTeam:      opts.HomeTeam,
		awayTeam:      opts.AwayTeam,
		targetDate:    opts.TargetDate,
		interval:      opts.Interval,
		seatCount:     opts.SeatCount,
		maxTotalPrice: opts.MaxTotalPrice,
		maxDistance:   opts.MaxDistance,

		positionCache:  make(map[string]map[ticketpro.SeatAddress]ticketpro.SeatPosition),
		notifiedGroups: make(map[string]struct{}),
	}
}

func (m *Monitor) check(ctx context.Context) error {
	html, err := m.ticketsClient.FetchMatches(ctx)
	if err != nil {
		return err
	}

	matches, err := tickets.ParserMatches(string(html), m.targetDate.Year())
	if err != nil {
		return fmt.Errorf("parse matches: %w", err)
	}

	match, found := tickets.FindTargetMatch(
		matches,
		m.homeTeam,
		m.awayTeam,
		m.targetDate,
	)

	if !found {
		log.Printf("Целевой матч не найден")
		return nil
	}

	if !match.SalesOpen {
		log.Println("Продажи ещё не открыты")
		return nil
	}

	if !m.salesNotified {
		message := fmt.Sprintf(
			"🏒 Продажи открыты!\n\n%s — %s\nДата: %s\n%s",
			match.HomeTeam,
			match.AwayTeam,
			match.Date.Format("02.01.2006 15:04"),
			match.TicketURL,
		)

		if err := m.notifier.SendMessage(ctx, message); err != nil {
			return fmt.Errorf("notify sales opening: %w", err)
		}

		m.salesNotified = true
	}

	log.Printf("Продажи открыты! EventID: %s", match.EventID)

	groups, err := m.findSeats(ctx, match.EventID)
	if err != nil {
		return fmt.Errorf("find seats: %w", err)
	}

	log.Printf("Найдено подходящих комбинаций: %d", len(groups))

	if len(groups) == 0 {
		return nil
	}

	if err := m.notifySeats(ctx, match, groups); err != nil {
		return err
	}

	return nil
}

func (m *Monitor) Run(ctx context.Context) {
	ticker := time.NewTicker(m.interval)
	defer ticker.Stop()

	if err := m.check(ctx); err != nil {
		log.Printf("check failed: %v", err)
	}

	for {
		select {
		case <-ticker.C:
			if err := m.check(ctx); err != nil {
				log.Printf("check failed: %v", err)
			}
		case <-ctx.Done():
			return
		}
	}
}

func (m *Monitor) findSeats(
	ctx context.Context,
	eventID string,
) ([]ticketpro.SeatGroup, error) {
	seats, err := m.ticketproClient.FetchPlaces(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("fetch places: %w", err)
	}

	index, err := m.getPositionIndex(ctx, eventID)
	if err != nil {
		return nil, err
	}

	groups := ticketpro.GroupSeatsByRow(seats)

	result := ticketpro.FindAdjacentSeats(
		groups,
		m.seatCount,
		index,
		m.maxDistance,
	)

	result = ticketpro.FilterByPrice(result, m.maxTotalPrice)
	ticketpro.SortByPrice(result)

	return result, nil
}

func (m *Monitor) getPositionIndex(
	ctx context.Context,
	eventID string,
) (map[ticketpro.SeatAddress]ticketpro.SeatPosition, error) {
	index, ok := m.positionCache[eventID]
	if ok {
		return index, nil
	}

	positions, err := m.ticketproClient.FetchPlan(ctx, eventID)
	if err != nil {
		return nil, fmt.Errorf("fetch plan: %w", err)
	}

	index = ticketpro.BuildPositionIndex(positions)

	m.positionCache[eventID] = index

	return index, nil
}

func (m *Monitor) notifySeats(
	ctx context.Context,
	match tickets.Match,
	groups []ticketpro.SeatGroup,
) error {
	for _, group := range groups {
		key := groupKey(match.EventID, group)

		if _, ok := m.notifiedGroups[key]; ok {
			continue
		}

		message := formatSeatsMessage(match, group)

		if err := m.notifier.SendMessage(ctx, message); err != nil {
			return fmt.Errorf("notify seats: %w", err)
		}

		m.notifiedGroups[key] = struct{}{}
	}

	return nil
}
