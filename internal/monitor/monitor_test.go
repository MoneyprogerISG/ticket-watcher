package monitor

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/MoneyprogerISG/ticket-watcher/internal/ticketpro"
)

const ticketURL = "https://widget.ticketpro.by/event/123?widget_id=3"

type fakeSchedule struct {
	link    string
	onFetch func()
}

func (s *fakeSchedule) FetchMatches(context.Context) ([]byte, error) {
	if s.onFetch != nil {
		s.onFetch()
	}
	return []byte(fmt.Sprintf(`<a class="match-item" href="%s">
		<span class="match-day">12</span><span class="match-month">янв</span>
		<span class="match-times">18:30</span><span class="match-title">Минск — Гости</span>
	</a>`, s.link)), nil
}

type fakeTicketpro struct {
	seats     []ticketpro.Seat
	positions []ticketpro.SeatPosition
	err       error
	fetches   int
}

func (s *fakeTicketpro) FetchPlaces(context.Context, string) ([]ticketpro.Seat, error) {
	s.fetches++
	return s.seats, s.err
}

func (s *fakeTicketpro) FetchPlan(context.Context, string) ([]ticketpro.SeatPosition, error) {
	return s.positions, nil
}

type fakeNotifier struct {
	err      error
	messages []string
}

func (n *fakeNotifier) SendMessage(_ context.Context, message string) error {
	if n.err != nil {
		return n.err
	}
	n.messages = append(n.messages, message)
	return nil
}

func newTestMonitor() (*Monitor, *fakeSchedule, *fakeTicketpro, *fakeNotifier) {
	schedule := &fakeSchedule{link: ticketURL}
	places := &fakeTicketpro{}
	for i, price := range []float64{100, 50, 40, 30, 20, 10, 5} {
		address := fmt.Sprintf("Трибуна: А, Сектор: Б, Ряд: 8, Место: %d", i+1)
		places.seats = append(places.seats, ticketpro.Seat{
			Address: address, Status: ticketpro.StatusAvailable, Price: ticketpro.Price{Value: price},
		})
		places.positions = append(places.positions, ticketpro.SeatPosition{Name: address, X: float64(i)})
	}
	notifier := &fakeNotifier{}
	opts := Options{
		HomeTeam: "Минск", AwayTeam: "Гости",
		TargetDate: time.Date(2027, 1, 12, 18, 30, 0, 0, time.FixedZone("Minsk", 3*60*60)),
		Interval:   time.Millisecond, SeatCount: 2, MaxTotalPrice: 120.50, MaxDistance: 2,
	}
	return NewMonitor(schedule, places, notifier, opts), schedule, places, notifier
}

func TestRunStartupAndClosedSales(t *testing.T) {
	for _, failFirst := range []bool{false, true} {
		t.Run(fmt.Sprintf("failFirst=%t", failFirst), func(t *testing.T) {
			m, schedule, places, notifier := newTestMonitor()
			schedule.link = ""
			if failFirst {
				notifier.err = errors.New("startup send failed")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			checks := 0
			schedule.onFetch = func() {
				notifier.err = nil
				checks++
				if checks == 3 {
					cancel()
				}
			}
			m.Run(ctx)
			want := "🟢 Мониторинг запущен!\n\n🏒 Минск — Гости\n📅 12.01.2027, 18:30\n" +
				"🎟 Количество соседних мест: 2\n💰 Максимальная общая стоимость: 120.50 BYN\n" +
				"🔄 Интервал проверки: 0.001 с"
			if checks != 3 || places.fetches != 0 || len(notifier.messages) != 1 || notifier.messages[0] != want {
				t.Fatalf("checks=%d Ticketpro calls=%d messages=%q", checks, places.fetches, notifier.messages)
			}
		})
	}
}

func TestOpenSalesWithSeats(t *testing.T) {
	m, schedule, places, notifier := newTestMonitor()
	ctx := t.Context()
	schedule.link = ""
	if err := m.check(ctx); err != nil || len(notifier.messages) != 0 {
		t.Fatalf("closed sales: err=%v messages=%q", err, notifier.messages)
	}
	schedule.link = ticketURL
	notifier.err = errors.New("send failed")
	if err := m.check(ctx); !errors.Is(err, notifier.err) || m.salesNotified || m.seatsNotified {
		t.Fatalf("failed combined send: err=%v sales=%t seats=%t", err, m.salesNotified, m.seatsNotified)
	}
	notifier.err = nil
	if err := m.check(ctx); err != nil {
		t.Fatal(err)
	}
	want := "🏒 Продажи открыты!\n\nМинск — Гости\n📅 12.01.2027, 18:30\n\n" +
		"🎟 Найдено подходящих комбинаций: 5\n\nЛучшие варианты:\n" +
		"1. Трибуна А, сектор Б, ряд 8\n   Места: 6, 7\n   Общая стоимость: 15.00 BYN\n\n" +
		"2. Трибуна А, сектор Б, ряд 8\n   Места: 5, 6\n   Общая стоимость: 30.00 BYN\n\n" +
		"3. Трибуна А, сектор Б, ряд 8\n   Места: 4, 5\n   Общая стоимость: 50.00 BYN\n\n" +
		"🔗 Купить билеты: " + ticketURL
	if len(notifier.messages) != 1 || notifier.messages[0] != want {
		t.Fatalf("unexpected opening messages: %q", notifier.messages)
	}
	places.seats[0].Price.Value = 1 // A previously over-budget combination now qualifies.
	if err := m.check(ctx); err != nil || len(notifier.messages) != 1 {
		t.Fatalf("changed seats: err=%v messages=%q", err, notifier.messages)
	}
}

func TestOpenSalesThenSeatsAppear(t *testing.T) {
	for _, tc := range []struct {
		name       string
		searchErr  error
		wantStatus string
	}{
		{"no seats", nil, "Найдено подходящих комбинаций: 0"},
		{"search unavailable", errors.New("places unavailable"), "Пока не удалось проверить места"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _, places, notifier := newTestMonitor()
			ctx := t.Context()
			available := places.seats
			places.seats, places.err = nil, tc.searchErr
			notifier.err = errors.New("send failed")
			if err := m.check(ctx); !errors.Is(err, notifier.err) || m.salesNotified || m.seatsNotified {
				t.Fatalf("failed opening send: err=%v sales=%t seats=%t", err, m.salesNotified, m.seatsNotified)
			}
			notifier.err = nil
			for range 2 {
				if err := m.check(ctx); err != nil {
					t.Fatal(err)
				}
			}
			if len(notifier.messages) != 1 || !strings.Contains(notifier.messages[0], "Продажи открыты!") ||
				!strings.Contains(notifier.messages[0], ticketURL) || !strings.Contains(notifier.messages[0], tc.wantStatus) {
				t.Fatalf("unexpected opening messages: %q", notifier.messages)
			}

			places.seats, places.err = available[:2], nil
			places.seats[0].Price.Value = 2
			notifier.err = errors.New("send failed")
			if err := m.check(ctx); !errors.Is(err, notifier.err) || !m.salesNotified || m.seatsNotified {
				t.Fatalf("failed seats send: err=%v sales=%t seats=%t", err, m.salesNotified, m.seatsNotified)
			}
			notifier.err = nil
			for range 2 {
				if err := m.check(ctx); err != nil {
					t.Fatal(err)
				}
			}
			if len(notifier.messages) != 2 {
				t.Fatalf("expected opening and seats messages, got %q", notifier.messages)
			}
			second := notifier.messages[1]
			for _, want := range []string{"Появились подходящие места!", "Найдено подходящих комбинаций: 1",
				"Места: 1, 2", "52.00 BYN", ticketURL} {
				if !strings.Contains(second, want) {
					t.Errorf("seats message missing %q: %q", want, second)
				}
			}
		})
	}
}
