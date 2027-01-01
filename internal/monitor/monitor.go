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

type matchSource interface {
	FetchMatches(context.Context) ([]byte, error)
}

type seatSource interface {
	FetchPlaces(context.Context, string) ([]ticketpro.Seat, error)
	FetchPlan(context.Context, string) ([]ticketpro.SeatPosition, error)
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
	ticketsClient   matchSource
	ticketproClient seatSource

	opts          Options
	positionCache map[string]map[ticketpro.SeatAddress]ticketpro.SeatPosition
	notifier      Notifier
	salesNotified bool
	seatsNotified bool
}

func NewMonitor(
	ticketsClient matchSource,
	ticketproClient seatSource,
	notifier Notifier,
	opts Options,
) *Monitor {
	return &Monitor{
		ticketsClient:   ticketsClient,
		ticketproClient: ticketproClient,
		notifier:        notifier,

		opts:          opts,
		positionCache: make(map[string]map[ticketpro.SeatAddress]ticketpro.SeatPosition),
	}
}

func (m *Monitor) check(ctx context.Context) error {
	html, err := m.ticketsClient.FetchMatches(ctx)
	if err != nil {
		return err
	}

	matches, err := tickets.ParserMatches(
		string(html),
		m.opts.TargetDate.Year(),
	)
	if err != nil {
		return fmt.Errorf("parse matches: %w", err)
	}

	match, found := tickets.FindTargetMatch(
		matches,
		m.opts.HomeTeam,
		m.opts.AwayTeam,
		m.opts.TargetDate,
	)

	if !found {
		log.Printf("Целевой матч не найден")
		return nil
	}

	if !match.SalesOpen {
		log.Println("Продажи ещё не открыты")
		return nil
	}

	log.Printf("Продажи открыты! EventID: %s", match.EventID)

	groups, err := m.findSeats(ctx, match.EventID)
	if err != nil {
		log.Printf("find seats: %v", err)
	} else {
		log.Printf("Найдено подходящих комбинаций: %d", len(groups))
	}

	if m.salesNotified && (m.seatsNotified || len(groups) == 0) {
		return nil
	}

	message := formatSalesMessage(match, groups, !m.salesNotified, err == nil)
	if err := m.notifier.SendMessage(ctx, message); err != nil {
		return fmt.Errorf("notify match: %w", err)
	}

	m.salesNotified = true
	m.seatsNotified = len(groups) > 0
	return nil
}

func (m *Monitor) Run(ctx context.Context) {
	ticker := time.NewTicker(m.opts.Interval)
	defer ticker.Stop()

	startupNotified := false
	for ctx.Err() == nil {
		if !startupNotified {
			if err := m.notifier.SendMessage(ctx, formatStartupMessage(m.opts)); err != nil {
				log.Printf("notify startup: %v", err)
			} else {
				startupNotified = true
			}
		}
		if err := m.check(ctx); err != nil {
			log.Printf("check failed: %v", err)
		}
		select {
		case <-ticker.C:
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
		m.opts.SeatCount,
		index,
		m.opts.MaxDistance,
	)

	result = ticketpro.FilterByPrice(result, m.opts.MaxTotalPrice)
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
