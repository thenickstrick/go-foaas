package renderers

import "github.com/gin-gonic/gin"

func jsonRenderer() *Renderer {
	return &Renderer{
		Name: "JSON",
		Mime: "application/json",
		Render: func(c *gin.Context, data *Data) {
			c.JSON(data.StatusOrDefault(), gin.H{
				"message":  data.Message,
				"subtitle": data.Subtitle,
			})
		},
	}
}
