package path

import (
	"database/sql"
	"url/helper"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, db *sql.DB) {
	r.POST("/shorten", func(c *gin.Context) { helper.ShortenURL(c, db) })
	r.GET("/:short_code", func(c *gin.Context) { helper.RedirectURL(c, db) })
}
