package main

import (
	"encoding/json"
	"log"

	"github.com/latoucr/tcgdex-go-sdk/pkg/request"
	tcg "github.com/latoucr/tcgdex-go-sdk/pkg/service"
)

func main() {
	client := tcg.NewClient()

	sets, err := client.GetSets(
		request.Filter("name", "base"),
	)
	if err != nil {
		log.Fatalf("failed to get sets: %v", err)
	}

	data, err := json.MarshalIndent(sets, "", "  ")
	if err != nil {
		log.Fatalf("failed to marshal sets: %v", err)
	}

	log.Printf("Sets: %s", data)
}
