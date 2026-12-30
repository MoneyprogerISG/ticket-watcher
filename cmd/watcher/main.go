package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/MoneyprogerISG/ticket-watcher/internal/config"
	"github.com/MoneyprogerISG/ticket-watcher/internal/monitor"
	"github.com/MoneyprogerISG/ticket-watcher/internal/telegram"
	"github.com/MoneyprogerISG/ticket-watcher/internal/ticketpro"
	"github.com/MoneyprogerISG/ticket-watcher/internal/tickets"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	ticketsClient, err := tickets.NewClient()
	if err != nil {
		log.Fatalf("create tickets client: %v", err)
	}

	ticketproClient := ticketpro.NewClient()

	telegramClient := telegram.NewClient(
		cfg.TelegramToken,
		cfg.TelegramChatID,
	)

	watcher := monitor.NewMonitor(
		ticketsClient,
		ticketproClient,
		telegramClient,
		monitor.Options{
			HomeTeam:      cfg.HomeTeam,
			AwayTeam:      cfg.AwayTeam,
			TargetDate:    cfg.TargetDate,
			Interval:      cfg.Interval,
			SeatCount:     cfg.SeatCount,
			MaxTotalPrice: cfg.MaxTotalPrice,
			MaxDistance:   cfg.MaxDistance,
		},
	)

	log.Printf(
		"Мониторинг запущен: %s — %s, %s",
		cfg.HomeTeam,
		cfg.AwayTeam,
		cfg.TargetDate.Format("02.01.2006 15:04"),
	)

	if err := telegramClient.SendMessage(
		ctx,
		"🟢 Ticket Watcher запущен!\n"+
			"Мониторинг матча Динамо-Минск — Локомотив начался.",
	); err != nil {
		log.Printf("notify startup: %v", err)
	}

	watcher.Run(ctx)

	log.Println("Мониторинг завершён")
}
