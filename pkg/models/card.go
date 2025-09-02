package models

import (
	"time"
)

type CardBrief struct {
	ID      string `json:"id"`
	LocalID string `json:"localId"`
	Name    string `json:"name"`
	Image   string `json:"image"`
}

type Card struct {
	ID          string      `json:"id"`
	LocalID     string      `json:"localId"`
	Name        string      `json:"name"`
	Image       *string     `json:"image"`
	Category    string      `json:"category"` // Card Type (e.g. Pokémon, Trainer, Energy)
	Illustrator *string     `json:"illustrator"`
	Rarity      *string     `json:"rarity"`
	Set         SetBrief    `json:"set"`
	Variants    CardVariant `json:"variants"`
	HP          *int        `json:"hp"`
	Description *string     `json:"description"`
	Boosters    *[]string   `json:"boosters"`
	Pricing     *Pricing    `json:"pricing"`
	Updated     time.Time   `json:"updated"`
}

type CardVariant struct {
	Normal       bool `json:"normal"`
	Reverse      bool `json:"reverse"`
	Holo         bool `json:"holo"`
	FirstEdition bool `json:"firstEdition"`
	WPromo       bool `json:"wPromo"`
}
