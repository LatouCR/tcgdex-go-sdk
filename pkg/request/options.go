package request

import (
	"log"
	"strconv"
	"strings"
)

// API-compliant query parameter keys
const (
	sortFieldKey       = "sort:field"
	sortOrderKey       = "sort:order"
	paginationPageKey  = "pagination:page"
	paginationItemsKey = "pagination:itemsPerPage"
)

// Option modifies a Request's query parameters.
type Option func(r *Request)

// Query builds a query string from multiple filters and returns an Option.
// Example: Query(Filter("name", "pikachu"), StrictEqualFilter("rarity", "Rare"))
func Query(opts ...Option) Option {
	return func(r *Request) {
		for _, opt := range opts {
			opt(r)
		}
	}
}

// Includes is an alias for LikeFilter (laxist contains)
func Includes(key, value string) Option {
	return LikeFilter(key, value)
}

// Equals is an alias for StrictEqualFilter
func Equals(key, value string) Option {
	return StrictEqualFilter(key, value)
}

// Filter adds a filter to the request. Supports all tcgdex.dev filter prefixes.
// See docs: https://tcgdex.dev/rest/filtering-sorting-pagination
func Filter(key, value string) Option {
	return func(r *Request) {
		r.options[key] = value
	}
}

// MultiValueFilter adds a filter with multiple values separated by '|'.
func MultiValueFilter(key string, values ...string) Option {
	return func(r *Request) {
		r.options[key] = strings.Join(values, "|")
	}
}

// LikeFilter (laxist contains, default)
func LikeFilter(key, value string) Option {
	return Filter(key, value)
}

// NotLikeFilter (laxist not contains)
func NotLikeFilter(key, value string) Option {
	return Filter(key, "not:"+value)
}

// StrictEqualFilter
func StrictEqualFilter(key, value string) Option {
	return Filter(key, "eq:"+value)
}

// StrictNotEqualFilter
func StrictNotEqualFilter(key, value string) Option {
	return Filter(key, "neq:"+value)
}

// GreaterOrEqualFilter
func GreaterOrEqualFilter(key string, value int) Option {
	return Filter(key, "gte:"+strconv.Itoa(value))
}

// LesserOrEqualFilter
func LesserOrEqualFilter(key string, value int) Option {
	return Filter(key, "lte:"+strconv.Itoa(value))
}

// GreaterThanFilter
func GreaterThanFilter(key string, value int) Option {
	return Filter(key, "gt:"+strconv.Itoa(value))
}

// LesserThanFilter
func LesserThanFilter(key string, value int) Option {
	return Filter(key, "lt:"+strconv.Itoa(value))
}

// IsNullFilter
func IsNullFilter(key string) Option {
	return Filter(key, "null:")
}

// IsNotNullFilter
func IsNotNullFilter(key string) Option {
	return Filter(key, "notnull:")
}

// GetUnique sets pagination to return only one result (page 1, 1 item per page).
// This is useful when you want to get a single unique result without manually setting pagination.
func GetUnique() Option {
	return Paginate(1, 1)
}

// Paginate sets pagination parameters.
func Paginate(page, itemsPerPage int) Option {
	if page < 1 {
		log.Printf("Provided page [%d] is less than 1, defaulting to 1\n", page)
		page = 1
	}
	if itemsPerPage < 1 {
		log.Printf("Provided itemsPerPage [%d] is less than 1, defaulting to 1\n", itemsPerPage)
		itemsPerPage = 1
	}
	return func(r *Request) {
		r.options[paginationPageKey] = strconv.Itoa(page)
		r.options[paginationItemsKey] = strconv.Itoa(itemsPerPage)
	}
}

// Sort sets sorting field and order (ASC/DESC).
func Sort(field string, order string) Option {
	if order != "ASC" && order != "DESC" {
		log.Printf("Invalid sort order [%s], defaulting to ASC\n", order)
		order = "ASC"
	}
	return func(r *Request) {
		r.options[sortFieldKey] = field
		r.options[sortOrderKey] = order
	}
}
