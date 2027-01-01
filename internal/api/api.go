// Package api holds the routes of the service.
package api

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-golpher/golpher"
)

// Greeting is the answer of GET /greetings/:name.
type Greeting struct {
	Message string `json:"message"`
}

// New returns the whole API as a standard http.Handler.
func New(log *slog.Logger) http.Handler {
	app := golpher.New(golpher.AppConfig{
		// Golpher answers an unknown error with a plain 500. The details stay in the log.
		ErrorObserver: func(req *golpher.Request, _ *golpher.Response, err error) {
			log.Error("request failed", "method", req.Raw().Method, "path", req.Raw().URL.Path, "error", err)
		},
	})
	app.Use(golpher.Recover())

	app.GET("/health", func(_ *golpher.Request, res *golpher.Response) error {
		return res.JSON(map[string]string{"status": "ok"})
	})
	app.GET("/greetings/:name", greet)
	return app
}

func greet(req *golpher.Request, res *golpher.Response) error {
	name := strings.TrimSpace(req.Param("name"))
	if len(name) > 100 {
		return golpher.ErrorGolpher{Code: http.StatusBadRequest, Message: "the name has more than 100 bytes"}
	}
	return res.JSON(Greeting{Message: "Hello, " + name + "!"})
}
