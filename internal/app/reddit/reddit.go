package reddit

import (
	"net/http"

	"github.com/mark47B/reddit-clone/internal/configs"
)

type Reddit struct {
	Router       http.Handler
	ServerConfig *configs.HTTPConfig
}

func NewReddit(cfg *configs.HTTPConfig) *Reddit {
	router := NewRouter()
	return &Reddit{
		Router:       router,
		ServerConfig: cfg,
	}
}
