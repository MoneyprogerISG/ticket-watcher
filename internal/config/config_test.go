package config

import (
	"testing"
	"time"
)

func setValidEnv(t *testing.T) {
	t.Helper()

	t.Setenv("TELEGRAM_BOT_TOKEN", "test-token")
	t.Setenv("TELEGRAM_CHAT_ID", "123456789")
	t.Setenv("HOME_TEAM", "Динамо-Минск")
	t.Setenv("AWAY_TEAM", "Локомотив")
	t.Setenv("TARGET_DATE", "2027-02-22T19:00:00+03:00")
	t.Setenv("CHECK_INTERVAL", "60s")
	t.Setenv("SEAT_COUNT", "3")
	t.Setenv("MAX_TOTAL_PRICE", "1200")
	t.Setenv("MAX_DISTANCE", "18")
}

func TestLoad_ValidConfig(t *testing.T) {
	setValidEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedDate := time.Date(
		2027, 2, 22, 19, 0, 0, 0,
		time.FixedZone("Minsk", 3*60*60),
	)

	if cfg.TelegramToken != "test-token" {
		t.Error("incorrect telegram token")
	}

	if cfg.TelegramChatID != 123456789 {
		t.Error("incorrect chat ID")
	}

	if cfg.HomeTeam != "Динамо-Минск" {
		t.Error("incorrect home team")
	}

	if cfg.AwayTeam != "Локомотив" {
		t.Error("incorrect away team")
	}

	if !cfg.TargetDate.Equal(expectedDate) {
		t.Errorf("incorrect target date: %v", cfg.TargetDate)
	}

	if cfg.Interval != time.Minute {
		t.Errorf("incorrect interval: %v", cfg.Interval)
	}

	if cfg.SeatCount != 3 {
		t.Errorf("incorrect seat count: %d", cfg.SeatCount)
	}

	if cfg.MaxTotalPrice != 1200 {
		t.Errorf("incorrect max price: %v", cfg.MaxTotalPrice)
	}

	if cfg.MaxDistance != 18 {
		t.Errorf("incorrect max distance: %v", cfg.MaxDistance)
	}
}

func TestLoad_InvalidConfig(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{"empty token", "TELEGRAM_BOT_TOKEN", ""},
		{"invalid chat ID", "TELEGRAM_CHAT_ID", "abc"},
		{"zero chat ID", "TELEGRAM_CHAT_ID", "0"},
		{"empty home team", "HOME_TEAM", ""},
		{"empty away team", "AWAY_TEAM", ""},
		{"invalid date", "TARGET_DATE", "invalid"},
		{"invalid interval", "CHECK_INTERVAL", "abc"},
		{"zero interval", "CHECK_INTERVAL", "0s"},
		{"negative interval", "CHECK_INTERVAL", "-5s"},
		{"invalid seat count", "SEAT_COUNT", "abc"},
		{"zero seats", "SEAT_COUNT", "0"},
		{"negative seats", "SEAT_COUNT", "-3"},
		{"invalid price", "MAX_TOTAL_PRICE", "abc"},
		{"zero price", "MAX_TOTAL_PRICE", "0"},
		{"negative price", "MAX_TOTAL_PRICE", "-100"},
		{"NaN price", "MAX_TOTAL_PRICE", "NaN"},
		{"infinite price", "MAX_TOTAL_PRICE", "+Inf"},
		{"invalid distance", "MAX_DISTANCE", "abc"},
		{"zero distance", "MAX_DISTANCE", "0"},
		{"negative distance", "MAX_DISTANCE", "-18"},
		{"NaN distance", "MAX_DISTANCE", "NaN"},
		{"infinite distance", "MAX_DISTANCE", "+Inf"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(tt.key, tt.value)

			_, err := Load()

			if err == nil {
				t.Errorf(
					"expected error for %s=%q",
					tt.key,
					tt.value,
				)
			}
		})
	}
}
