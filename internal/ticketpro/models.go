package ticketpro

type SeatStatus string

const (
	StatusAvailable SeatStatus = "AVAILABLE"
	StatusPurchased SeatStatus = "PURCHASED"
)

type PlacesResponse struct {
	Seats []Seat `json:"seats"`
}

type Seat struct {
	ID      string `json:"id"`
	Price   `json:"price"`
	Address string     `json:"address"`
	Type    string     `json:"type"`
	Status  SeatStatus `json:"status"`
}

type Price struct {
	ID           string  `json:"id"`
	Value        float64 `json:"value"`
	Color        string  `json:"color"`
	CurrencyCode string  `json:"currencyCode"`
}

type SeatAddress struct {
	Tribune string
	Sector  string
	Row     int
	Number  int
}

type RowKey struct {
	Tribune string
	Sector  string
	Row     int
}

type ParsedSeat struct {
	Seat    Seat
	Address SeatAddress
}

type SeatGroup struct {
	RowKey     RowKey
	Seats      []ParsedSeat
	TotalPrice float64
}

func (s Seat) IsAvailable() bool {
	return s.Status == StatusAvailable
}
