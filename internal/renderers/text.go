package renderers

import "github.com/gin-gonic/gin"

func textRenderer() *Renderer {
	return &Renderer{
		Name: "Text",
		Mime: "text/plain",
		Render: func(c *gin.Context, data *Data) {
			c.String(data.StatusOrDefault(), "%s %s", data.Message, data.Subtitle)
		},
	}
}
