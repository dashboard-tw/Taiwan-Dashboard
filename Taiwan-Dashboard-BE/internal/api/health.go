package api

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type healthStatus struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

func health(db Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		body := healthStatus{Status: "ok", Database: "ok"}
		status := http.StatusOK
		if err := db.Ping(c.Request.Context()); err != nil {
			body.Status = "degraded"
			body.Database = "unavailable"
			status = http.StatusServiceUnavailable
		}
		c.Header("Cache-Control", "no-store")
		writeData(c, status, body, nil)
	}
}
