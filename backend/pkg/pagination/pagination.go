// Package pagination provides a small, generic limit/offset value type used by
// list endpoints and repository queries. No business logic.
package pagination

// DefaultLimit and MaxLimit bound the page size when callers don't specify one
// or ask for too much.
const (
	DefaultLimit = 20
	MaxLimit     = 1000
)

// Pagination is a clamped limit/offset pair. Construct it with New so bounds are
// always enforced; the zero value is not valid.
type Pagination struct {
	limit  int
	offset int
}

// New returns a Pagination with limit clamped to (0, MaxLimit] (falling back to
// def, then DefaultLimit) and offset floored at 0.
func New(limit, offset, def int) Pagination {
	if def <= 0 || def > MaxLimit {
		def = DefaultLimit
	}
	if limit <= 0 {
		limit = def
	} else if limit > MaxLimit {
		limit = MaxLimit
	}
	if offset < 0 {
		offset = 0
	}
	return Pagination{limit: limit, offset: offset}
}

// Limit returns the clamped page size.
func (p Pagination) Limit() int { return p.limit }

// Offset returns the clamped row offset.
func (p Pagination) Offset() int { return p.offset }

// Meta describes a page of results for inclusion in a response body.
type Meta struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
	Total  int `json:"total,omitempty"`
}

// Meta returns page metadata; pass total<0 when the total count is unknown.
func (p Pagination) Meta(total int) Meta {
	m := Meta{Limit: p.limit, Offset: p.offset}
	if total >= 0 {
		m.Total = total
	}
	return m
}
