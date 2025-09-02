package main

import (
	"encoding/json"
	"log"

	tcg "github.com/latoucr/tcgdex-go-sdk/pkg/service"
)

func main() {
	c := tcg.NewClient()

	card, err := c.GetCardByNameAndNumber("Sylveon ex", "156")
	if err != nil {
		log.Fatalf("failed to get cards: %v", err)
	}

	cardJSON, _ := json.Marshal(card)
	log.Printf("Found card: %s", cardJSON)
}
