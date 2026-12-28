package main

import (
	"context"
	"fmt"
	"log"

	"github.com/MoneyprogerISG/ticket-watcher/internal/ticketpro"
)

func main() {
	ctx := context.Background()
	client := ticketpro.NewClient()

	seats, err := client.FetchPlaces(ctx, "49679")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Всего мест:", len(seats))

	// available := 0

	// for _, seat := range seats {
	// 	if !seat.IsAvailable() {
	// 		continue
	// 	}
	// 	address, err := ticketpro.ParserAddress(seat.Address)
	// 	if err != nil {
	// 		log.Printf("parse address: %v", err)
	// 		continue
	// 	}

	// 	fmt.Printf("%+v\n", address)
	// }

	// groups := ticketpro.GroupSeatsByRow(seats)

	// for key, group := range groups {
	// 	fmt.Printf(
	// 		"Трибуна: %s, Сектор: %s, Ряд: %d\n",
	// 		key.Tribune,
	// 		key.Sector,
	// 		key.Row,
	// 	)

	// 	for _, seat := range group {
	// 		fmt.Printf("%d ", seat.Address.Number)
	// 	}

	// 	fmt.Println()
	// }

	// result := ticketpro.FindAdjacentSeats(groups, 3)

	// fmt.Println("Найдено комбинаций:", len(result))

	// for _, group := range result {
	// 	fmt.Printf(
	// 		"Трибуна: %s, Сектор: %s, Ряд: %d\n",
	// 		group.RowKey.Tribune,
	// 		group.RowKey.Sector,
	// 		group.RowKey.Row,
	// 	)

	// 	fmt.Print("Места: ")

	// 	for _, seat := range group.Seats {
	// 		fmt.Printf("%d ", seat.Address.Number)
	// 	}

	// 	fmt.Printf("\nСтоимость: %.2f BYN\n\n", group.TotalPrice)
	// }

	// fmt.Println("Свободных мест:", available)

	positions, err := client.FetchPlan(ctx, "49679")
	if err != nil {
		log.Fatal(err)
	}

	index := ticketpro.BuildPositionIndex(positions)
	groups := ticketpro.GroupSeatsByRow(seats)

	result := ticketpro.FindAdjacentSeats(
		groups, 3, index, 18,
	)

	filtered := ticketpro.FilterByPrice(result, 1200)

	ticketpro.SortByPrice(filtered)

	fmt.Println("Всего комбинаций:", len(result))
	fmt.Println("Подходят по бюджету:", len(filtered))
}
