package pokeapi

import (
	"fmt"
	"io"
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

func (c *Client) Get(pageUrl *string) ([]byte, error) {
	if data, ok := c.Cache.Get(*pageUrl); ok {
		return data, nil
	}

	res, err := c.Client.Get(*pageUrl)
	if err != nil {
		return make([]byte, 0), err
	}

	body, err := io.ReadAll(res.Body)
	defer res.Body.Close()
	if res.StatusCode > 299 {
		err := fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
		return make([]byte, 0), err
	}
	if err != nil {
		return make([]byte, 0), err
	}

	c.Cache.Add(*pageUrl, body)

	return body, nil
}
