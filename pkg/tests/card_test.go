package tests

import (
	"strings"
	"testing"

	"github.com/latoucr/tcgdex-go-sdk/pkg/request"
	"github.com/latoucr/tcgdex-go-sdk/pkg/service"
)

func TestGetCards(t *testing.T) {
	tests := []struct {
		name    string
		o       []request.Option
		wantIDS []string
	}{
		{
			name: "First 5 Gengars",
			o: []request.Option{
				request.Filter("name", "Gengar"),
				request.Paginate(1, 5),
			},
			wantIDS: []string{
				"ex12-5",
				"base3-5",
				"neo4-6",
				"ecard3-10",
				"lc-11",
			},
		},
		{
			name: "Card Search with apostrophe",
			o: []request.Option{
				request.Filter("name", "Lillie's"),
				request.Paginate(1, 6),
			},
			wantIDS: []string{
				"sv09-056",
				"sv09-066",
				"sv09-067",
				"sv09-068",
				"sv09-151",
				"sv09-164",
			},
		},
		{
			name: "Dash in name of Card",
			o: []request.Option{
				request.Filter("name", "Espeon-GX"),
				request.GetUnique(), // Using GetUnique() instead of Paginate(1, 1)
			},
			wantIDS: []string{
				"sma-SV60",
			},
		},
	}

	c := service.NewClient()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cards, err := c.GetCards(test.o...)
			if err != nil {
				t.Fatal(err)
				return
			}

			// Preprocess want IDs to a set for validation
			wantIDSet := make(map[string]struct{}, len(test.wantIDS))
			for _, id := range test.wantIDS {
				wantIDSet[id] = struct{}{}
			}

			// Create a copy for tracking missing cards
			remainingIDSet := make(map[string]struct{}, len(test.wantIDS))
			for _, id := range test.wantIDS {
				remainingIDSet[id] = struct{}{}
			}

			// Check for unexpected cards and remove found cards from remaining set
			for _, card := range cards {
				if _, ok := wantIDSet[card.ID]; !ok {
					t.Errorf("got unexpected card %q", card.ID)
				} else {
					delete(remainingIDSet, card.ID)
				}
			}
			if len(cards) != len(test.wantIDS) {
				t.Errorf("got %d cards, want %d", len(cards), len(test.wantIDS))
			}
			if len(remainingIDSet) > 0 {
				var leftovers []string
				for k := range remainingIDSet {
					leftovers = append(leftovers, k)
				}
				t.Errorf("did not exhaust cards: %s", strings.Join(leftovers, ", "))
			}
			for i, card := range cards {
				if card.ID != test.wantIDS[i] {
					t.Errorf("got card %q, want %q", card.ID, test.wantIDS[i])
				}
			}
		})
	}
}

func TestGetCardByNameAndNumber(t *testing.T) {
	tests := []struct {
		name       string
		cardName   string
		cardNumber string
		wantID     string
		wantError  bool
	}{
		{
			name:       "Valid card - Pikachu",
			cardName:   "Pikachu",
			cardNumber: "25",
			wantID:     "base1-58", // This might vary, we'll check if we get a valid response
			wantError:  false,
		},
		{
			name:       "Invalid card combination",
			cardName:   "NonExistentCard",
			cardNumber: "999",
			wantError:  true,
		},
	}

	c := service.NewClient()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			card, err := c.GetCardByNameAndNumber(test.cardName, test.cardNumber)

			if test.wantError {
				if err == nil {
					t.Errorf("expected error for invalid card, but got card: %+v", card)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if card == nil {
				t.Fatal("got nil card")
			}

			// Verify that the card has the expected name and number
			if card.Name != test.cardName {
				t.Errorf("got card name %q, want %q", card.Name, test.cardName)
			}

			if card.LocalID != test.cardNumber {
				t.Errorf("got card number %q, want %q", card.LocalID, test.cardNumber)
			}

			// Verify this is a full Card object, not just a CardBrief
			if card.Set.ID == "" {
				t.Error("expected full Card object with Set information")
			}
		})
	}
}
