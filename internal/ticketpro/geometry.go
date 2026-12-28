package ticketpro

import "math"

func BuildPositionIndexIndex(
	positions []SeatPosition,
) map[SeatAddress]SeatPosition {
	index := make(map[SeatAddress]SeatPosition, len(positions))

	for _, position := range positions {
		if position.Name == "" {
			continue
		}

		address, err := ParserAddress(position.Name)
		if err != nil {
			continue
		}

		index[address] = position
	}

	return index
}

func Distance(a, b SeatPosition) float64 {
	dx := b.X - a.X
	dy := b.Y - a.Y

	return math.Hypot(dx, dy)
}

func CollectDistances(
	index map[SeatAddress]SeatPosition,
) []float64 {
	collectDistance := make([]float64, 0, len(index))

	for address, position := range index {
		nextAddress := address
		nextAddress.Number++

		nextPosition, ok := index[nextAddress]
		if !ok {
			continue
		}

		distance := Distance(position, nextPosition)

		collectDistance = append(collectDistance, distance)
	}

	return collectDistance
}

func IsPhysicallyAdjacent(
	a, b SeatAddress,
	index map[SeatAddress]SeatPosition,
	maxDistance float64,
) bool {
	if a.Tribune != b.Tribune ||
		a.Sector != b.Sector ||
		a.Row != b.Row {
		return false
	}

	if a.Number+1 != b.Number &&
		b.Number+1 != a.Number {
		return false
	}

	positionA, ok := index[a]
	if !ok {
		return false
	}

	positionB, ok := index[b]
	if !ok {
		return false
	}

	distance := Distance(positionA, positionB)
	return distance > 0 && distance <= maxDistance
}
