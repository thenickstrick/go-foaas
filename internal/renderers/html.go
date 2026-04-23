package renderers

import (
	"html"

	"github.com/gin-gonic/gin"
)

const htmlTemplate = `<!DOCTYPE html> <html> <head> <title>FOAAS - %[1]s %[2]s</title> <meta charset="utf-8"> <meta property="og:title" content="%[1]s %[2]s"> <meta property="og:description" content="%[1]s %[2]s"> <meta name="viewport" content="width=device-width, initial-scale=1"> <link href="//cdn.jsdelivr.net/npm/bootstrap@5.3.0/dist/css/bootstrap.min.css" rel="stylesheet"> </head> <body style="margin-top:40px;"> <div class="container"> <div id="view-10"> <div class="hero-unit"> <h1>%[1]s</h1> <p><em>%[2]s</em></p> </div> </div> <p style="text-align: center"><a href="https://foaas.io">foaas.io</a></p> </div> </body> </html>`

func htmlRenderer() *Renderer {
	return &Renderer{
		Name: "HTML",
		Mime: "text/html",
		Render: func(c *gin.Context, data *Data) {
			// escape message/subtitle because they originate in URL params and can contain arbitrary text
			message := html.EscapeString(data.Message)
			subtitle := html.EscapeString(data.Subtitle)
			c.Header("Content-Type", "text/html")
			c.String(data.StatusOrDefault(), htmlTemplate, message, subtitle)
		},
	}
}
