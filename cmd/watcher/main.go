package main

import (
	"context"
	"fmt"
	"log"

	"github.com/MoneyprogerISG/ticket-watcher/internal/tickets"
)

func main() {
	ctx := context.Background()

	ticketsClient, err := tickets.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	err = ticketsClient.InitSession(ctx)
	if err != nil {
		log.Fatal(err)
	}

	html, err := ticketsClient.FetchMatches(ctx)
	if err != nil {
		log.Fatal(err)
	}

	matches, err := tickets.ParserMatches(string(html), 2027)
	if err != nil {
		log.Fatal(err)
	}

	targetDate, err := tickets.ParseMatchDate(
		"22", "фев", "19:00", 2027,
	)
	if err != nil {
		log.Fatal(err)
	}

	match, found := tickets.FindTargetMatch(
		matches,
		"Динамо-Минск",
		"Локомотив",
		targetDate,
	)

	if !found {
		fmt.Println("Целевой матч не найден")
		return
	}

	fmt.Printf("%+v\n", match)

	// for _, match := range matches {
	// 	fmt.Printf("%+v\n", match)
	// }
}
