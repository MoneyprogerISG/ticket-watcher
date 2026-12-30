package config

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"time"
)

type Config struct {
	TelegramToken  string
	TelegramChatID int64

	HomeTeam   string
	AwayTeam   string
	TargetDate time.Time

	Interval      time.Duration
	SeatCount     int
	MaxTotalPrice float64
	MaxDistance   float64
}

func Load() (Config, error) {
	var cfg Config

	cfg.TelegramToken = os.Getenv("TELEGRAM_BOT_TOKEN")
	if cfg.TelegramToken == "" {
		return Config{}, fmt.Errorf("TELEGRAM_BOT_TOKEN is empty")
	}

	chatID, err := strconv.ParseInt(
		os.Getenv("TELEGRAM_CHAT_ID"),
		10,
		64,
	)
	if err != nil {
		return Config{}, fmt.Errorf("invalid TELEGRAM_CHAT_ID: %w", err)
	}

	cfg.TelegramChatID = chatID

	cfg.HomeTeam = os.Getenv("HOME_TEAM")
	if cfg.HomeTeam == "" {
		return Config{}, fmt.Errorf("HOME_TEAM is empty")
	}

	cfg.AwayTeam = os.Getenv("AWAY_TEAM")
	if cfg.AwayTeam == "" {
		return Config{}, fmt.Errorf("AWAY_TEAM is empty")
	}

	date, err := time.Parse(time.RFC3339, os.Getenv("TARGET_DATE"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid TARGET_DATE: %w", err)
	}
	cfg.TargetDate = date

	interval, err := time.ParseDuration(
		os.Getenv("CHECK_INTERVAL"),
	)
	if err != nil {
		return Config{}, fmt.Errorf("invalid CHECK_INTERVAL: %w", err)
	}
	cfg.Interval = interval

	seats, err := strconv.Atoi(os.Getenv("SEAT_COUNT"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid SEAT_COUNT: %w", err)
	}
	cfg.SeatCount = seats

	maxTotalPrice, err := strconv.ParseFloat(os.Getenv("MAX_TOTAL_PRICE"), 64)
	if err != nil {
		return Config{}, fmt.Errorf("invalid MAX_TOTAL_PRICE: %w", err)
	}
	cfg.MaxTotalPrice = maxTotalPrice

	maxDistance, err := strconv.ParseFloat(os.Getenv("MAX_DISTANCE"), 64)
	if err != nil {
		return Config{}, fmt.Errorf("invalid MAX_DISTANCE: %w", err)
	}
	cfg.MaxDistance = maxDistance

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if c.TelegramChatID == 0 {
		return fmt.Errorf("TELEGRAM_CHAT_ID must not be zero")
	}

	if c.Interval <= 0 {
		return fmt.Errorf("CHECK_INTERVAL must be positive")
	}

	if c.SeatCount <= 0 {
		return fmt.Errorf("SEAT_COUNT must be positive")
	}

	if c.MaxTotalPrice <= 0 ||
		math.IsNaN(c.MaxTotalPrice) ||
		math.IsInf(c.MaxTotalPrice, 0) {
		return fmt.Errorf("MAX_TOTAL_PRICE must be positive and finite")
	}

	if c.MaxDistance <= 0 ||
		math.IsNaN(c.MaxDistance) ||
		math.IsInf(c.MaxDistance, 0) {
		return fmt.Errorf("MAX_DISTANCE must be positive and finite")
	}

	return nil
}
