package pokeapi

import (
	"net/http"
	"time"

	"github.com/KubaRocks/pokedexcli/internal/pokecache"
)

// Client
type Client struct {
	cache      *pokecache.Cache
	httpClient http.Client
}

func NewClient(timeout time.Duration, cacheInterval time.Duration) Client {
	return Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
