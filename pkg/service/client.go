package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/latoucr/tcgdex-go-sdk/pkg/models"
	"github.com/latoucr/tcgdex-go-sdk/pkg/request"
)

/**
Notes: This file contains the API endpoints for the TCG DEX API.
	endpointCards return a CardBrief[] response
	endpointCard & endpointCardByID returns a Card[] response.
	endpointSets & endpointSetByID returns a Set[] response.
	endpointSeries & endpointSeriesSingle returns a Series[] response.
*/

const (
	// ApiEndpoint is the endpoint for the TCG DEX ENGLISH API
	ApiEndpoint = "https://api.tcgdex.net/v2/en"
	// EndpointCards is the endpoint to get cards
	EndpointCards = ApiEndpoint + "/cards"
	// EndpointCard is the endpoint template to get a single card
	EndpointCard = ApiEndpoint + "/cards/{id}"
	// EndpointSets is the endpoint to get sets
	EndpointSets = ApiEndpoint + "/sets"
	// EndpointSet is the endpoint to get a single set
	EndpointSet = ApiEndpoint + "/sets/{id}"
	// EndpointCardById is the endpoint to get a card with its local id and set id
	EndpointCardById = ApiEndpoint + "/sets/{set_id}/{card_number}"
	// EndpointSeries is the endpoint to get series
	EndpointSeries = ApiEndpoint + "/series"
	// EndpointSeriesSingle is the endpoint to get a single series
	EndpointSeriesSingle = ApiEndpoint + "/series/{id}"
)

type Client interface {
	GetCards(o ...request.Option) ([]*models.CardBrief, error)
	GetCard(id string) (*models.Card, error)
	GetCardBySetAndNumber(setID string, cardNumber string) (*models.Card, error)
	GetCardByNameAndNumber(cardName string, cardNumber string) (*models.Card, error)
	GetSets(o ...request.Option) ([]*models.SetBrief, error)
	GetSet(id string) (*models.Set, error)
	// GetSeries(o ...request.Option) ([]*models.SeriesBrief, error)
	// GetSeriesSingle(o ...request.Option) (*models.Series, error)
}

type tcgdexClient struct {
	httpClient *http.Client
}

// NewClient creates a new TCGdex API client
func NewClient() Client {
	return &tcgdexClient{
		httpClient: &http.Client{},
	}
}

func (c *tcgdexClient) GetCards(options ...request.Option) ([]*models.CardBrief, error) {
	req := request.New(EndpointCards, options...)
	url, err := req.GetURL()
	if err != nil {
		return nil, fmt.Errorf("failed to build URL: %w", err)
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var cards []*models.CardBrief
	if err := json.NewDecoder(resp.Body).Decode(&cards); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return cards, nil
}

func (c *tcgdexClient) GetCard(id string) (*models.Card, error) {
	url := strings.Replace(EndpointCard, "{id}", id, 1)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var card *models.Card
	if err := json.NewDecoder(resp.Body).Decode(&card); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return card, nil
}

func (c *tcgdexClient) GetCardBySetAndNumber(setID string, cardNumber string) (*models.Card, error) {
	url := strings.Replace(EndpointCardById, "{set_id}", setID, 1)
	url = strings.Replace(url, "{card_number}", cardNumber, 1)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var card *models.Card
	if err := json.NewDecoder(resp.Body).Decode(&card); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return card, nil
}

func (c *tcgdexClient) GetCardByNameAndNumber(cardName string, cardNumber string) (*models.Card, error) {
	// First, search for cards by name with the specific number
	cards, err := c.GetCards(
		request.Filter("name", cardName),
		request.Filter("localId", cardNumber),
		request.GetUnique(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to search cards: %w", err)
	}

	if len(cards) == 0 {
		return nil, fmt.Errorf("no card found with name '%s' and number '%s'", cardName, cardNumber)
	}

	// Get the full card details using the ID from the brief card
	return c.GetCard(cards[0].ID)
}

func (c *tcgdexClient) GetSets(options ...request.Option) ([]*models.SetBrief, error) {
	req := request.New(EndpointSets, options...)
	url, err := req.GetURL()
	if err != nil {
		return nil, fmt.Errorf("failed to build URL: %w", err)
	}

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var sets []*models.SetBrief
	if err := json.NewDecoder(resp.Body).Decode(&sets); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return sets, nil
}

func (c *tcgdexClient) GetSet(id string) (*models.Set, error) {
	url := strings.Replace(EndpointSet, "{id}", id, 1)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var set *models.Set
	if err := json.NewDecoder(resp.Body).Decode(&set); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return set, nil
}
