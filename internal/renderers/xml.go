package renderers

import (
	"encoding/xml"
	"strings"

	"github.com/gin-gonic/gin"
)

const xmlTemplate = `<?xml version="1.0" encoding="UTF-8"?> <foaas:response xmlns:foaas="https://foaas.io/fuckoff"> <foaas:message>%s</foaas:message> <foaas:subtitle>%s</foaas:subtitle> </foaas:response>`

func xmlRenderer() *Renderer {
	return &Renderer{
		Name: "XML",
		Mime: "application/xml",
		Render: func(c *gin.Context, data *Data) {
			c.Header("Content-Type", "application/xml")
			c.String(data.StatusOrDefault(), xmlTemplate, escapeXML(data.Message), escapeXML(data.Subtitle))
		},
	}
}

// escapeXML wraps encoding/xml's text escaper; we need a string-returning helper
// because the payload is a raw template, not a struct we can marshal.
func escapeXML(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}
