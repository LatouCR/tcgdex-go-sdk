package models

import (
	"time"
)

type Pricing struct {
	TCGPlayer  TCGPlayerPricing
	CardMarket CardMarketPricing
}

type TCGPlayerPricing struct {
	// indicates the unit in which the card is sold
	Unit                 string            `json:"unit"`
	Normal               *TCGPlayerVariant `json:"normal"`
	Holofoil             *TCGPlayerVariant `json:"holofoil"`
	ReverseHolofoil      *TCGPlayerVariant `json:"reverse-holofoil"`
	FirstEdition         *TCGPlayerVariant `json:"first-edition"`
	FirstEditionHolofoil *TCGPlayerVariant `json:"first-edition-holofoil"`
	Unlimited            *TCGPlayerVariant `json:"unlimited"`
	UnlimitedHolofoil    *TCGPlayerVariant `json:"unlimited-holofoil"`
	UpdatedAt            time.Time         `json:"updated"`
}

type TCGPlayerVariant struct {
	LowPrice       *float64 `json:"lowPrice"`
	MidPrice       *float64 `json:"midPrice"`
	HighPrice      *float64 `json:"highPrice"`
	MarketPrice    *float64 `json:"marketPrice"`
	DirectLowPrice *float64 `json:"directLowPrice"`
}

type CardMarketPricing struct {
	// indicates the unit in which the card is sold
	Unit             string    `json:"unit"`
	AveragePrice     *float64  `json:"avg"`
	LowPrice         *float64  `json:"low"`
	TrendPrice       *float64  `json:"trend"`
	Average1         *float64  `json:"avg1"`
	Average7         *float64  `json:"avg7"`
	Average30        *float64  `json:"avg30"`
	AverageHolo      *float64  `json:"avg-holo"`
	AverageLowHolo   *float64  `json:"low-holo"`
	AverageTrendHolo *float64  `json:"trend-holo"`
	Average1Holo     *float64  `json:"avg1-holo"`
	Average7Holo     *float64  `json:"avg7-holo"`
	Average30Holo    *float64  `json:"avg30-holo"`
	UpdatedAt        time.Time `json:"updated"`
}
