package models

type SetBrief struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Logo      *string   `json:"logo"`
	Symbol    *string   `json:"symbol"`
	CardCount CardCount `json:"cardCount"`
}

type Set struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Logo        *string     `json:"logo"`
	Symbol      *string     `json:"symbol"`
	CardCount   CardCount   `json:"cardCount"`
	Serie       Serie       `json:"serie"`
	ReleaseDate string      `json:"releaseDate"`
	Legal       Legal       `json:"legal"`
	Boosters    *[]Boosters `json:"boosters"`
	Cards       []CardBrief `json:"cards"`
}

type Serie struct {
	ID   string     `json:"id"`
	Name string     `json:"name"`
	Logo string     `json:"logo"`
	Sets []SetBrief `json:"sets"`
}
