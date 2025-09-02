<p align="center">
	<a href="https://www.tcgdex.net">
		<img src="https://www.tcgdex.net/assets/og.png" width="90%" alt="TCGdex Main Image">
	</a>
</p>

# TCGDex GO SDK

The GO SDK provides a convenient access with the Open Source TCGdex API.

## Installation

#### How To install

`go get -u github.com/latucr/tcgdex-go-sdk` 


## Documentation

The full API/SDK documentation in progress at [API Documentation - TCGdex](https://tcgdex.dev/)

#### Basic Usage

```go
package main

import (
    "log"
    "github.com/latucr/tcgdx-go-sdk/pkg/request"
    tcg "github.com/latucr/tcgdx-go-sdk/pkg/service"
)

func main() {
    client := tcg.NewClient()
    
    // Get a specific card by name and number
    card, err := client.GetCardByNameAndNumber("Sylveon ex", "156")
    if err != nil {
        log.Fatal(err)
    }
    
    // Get sets with filters
    sets, err := client.GetSets(
        request.Filter("name", "base"),
    )
    if err != nil {
        log.Fatal(err)
    }
}
```

Check out the Examples directory for more examples.

### Filters

The SDK supports various filtering options:

```go
// Basic filters
request.Filter("name", "pikachu")              // Contains filter (default)
request.Includes("name", "pikachu")            // Alias for contains filter
request.Equals("rarity", "Rare")               // Alias for strict equal

// Comparison filters
request.StrictEqualFilter("rarity", "Rare")              // Exact match
request.StrictNotEqualFilter("rarity", "Common")         // Not equal
request.LikeFilter("name", "pika")                       // Contains (default)
request.NotLikeFilter("name", "pika")                    // Does not contain

// Numeric filters
request.GreaterThanFilter("hp", 100)           // hp > 100
request.GreaterOrEqualFilter("hp", 100)        // hp >= 100
request.LesserThanFilter("hp", 200)            // hp < 200
request.LesserOrEqualFilter("hp", 200)         // hp <= 200

// Null filters
request.IsNullFilter("illustrator")            // Field is null
request.IsNotNullFilter("illustrator")         // Field is not null

// Multiple values
request.MultiValueFilter("type", "Fire", "Water", "Grass")

// Combine multiple filters
request.Query(
    request.Filter("name", "pikachu"),
    request.StrictEqualFilter("rarity", "Rare"),
    request.GreaterThanFilter("hp", 50),
)
```

### Sorting

Sort results by any field in ascending or descending order:

```go
// Sort by name ascending
request.Sort("name", "ASC")

// Sort by hp descending  
request.Sort("hp", "DESC")

// Combined with filters
client.GetCards(
    request.Filter("type", "Fire"),
    request.Sort("hp", "DESC"),
)
```

### Pagination

Control result pagination:

```go
// Get page 2 with 50 items per page
request.Paginate(2, 50)

// Get only one result (useful for unique queries)
request.GetUnique()

// Combined example
client.GetCards(
    request.Filter("name", "charizard"),
    request.Paginate(1, 10),
    request.Sort("name", "ASC"),
)
```

### Endpoints 

Other endpoints used in the [API](https://tcgdex.dev/rest/other-fields) are not yet implemented. 


