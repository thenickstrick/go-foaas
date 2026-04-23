package renderers

import "github.com/gin-gonic/gin"

// Data carries the payload that renderers serialize. It lives on the gin
// context under ContextKey so that filters and the render step can mutate it.
// Status lets callers emit non-200 responses (e.g. the 622 "All The Fucks"
// fallback) through the normal render pipeline without a second write path.
type Data struct {
	Message  string
	Subtitle string
	Status   int
}

// StatusOrDefault lets renderers pick up an explicit status or fall back to 200
// when callers did not set one (the common case for normal operations).
func (d *Data) StatusOrDefault() int {
	if d.Status == 0 {
		return 200
	}
	return d.Status
}

const ContextKey = "foaas.render"

type Renderer struct {
	Name   string
	Mime   string
	Render func(c *gin.Context, data *Data)
}

// All returns the renderers in the order that matches the JS server's
// directory-read order (html, json, text, xml), which is what content
// negotiation falls back to when no Accept header is supplied.
func All() []*Renderer {
	rs := make([]*Renderer, 0, 4)
	rs = append(rs, htmlRenderer())
	rs = append(rs, jsonRenderer())
	rs = append(rs, textRenderer())
	rs = append(rs, xmlRenderer())
	return rs
}

// FromContext fetches the render payload that output() stashed on the context.
// Rendering cannot proceed without it, so a missing value is a programmer bug.
func FromContext(c *gin.Context) *Data {
	v, ok := c.Get(ContextKey)
	if !ok {
		return &Data{}
	}
	d, ok := v.(*Data)
	if !ok {
		return &Data{}
	}
	return d
}
