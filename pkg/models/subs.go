package models

type Variants struct {
	Normal       bool `json:"normal"`
	Reverse      bool `json:"reverse"`
	Holo         bool `json:"holo"`
	FirstEdition bool `json:"firstEdition"`
	WPromo       bool `json:"wPromo"`
}

type Legal struct {
	Standard bool `json:"standard"`
	Expanded bool `json:"expanded"`
}

type Boosters struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Logo          *string `json:"logo"`
	Artwork_Front *string `json:"artwork_front"`
	Artwork_Back  *string `json:"artwork_back"`
}

type CardCount struct {
	Total        int `json:"total"`
	Official     int `json:"official"`
	Reverse      int `json:"reverse"`
	Holo         int `json:"holo"`
	FirstEdition int `json:"firstEdition"`
}
