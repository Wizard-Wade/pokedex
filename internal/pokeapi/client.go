package pokeapi

import (
	"net/http"
	"time"

	"github.com/Wizard-Wade/go-pokedex/internal/pokecache"
)

// Client -
type Client struct {
	Client http.Client
	Cache  pokecache.Cache
}

// NewClient -
func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		Client: http.Client{
			Timeout: timeout,
		},
		Cache: *pokecache.NewCache(cacheInterval),
	}
}
