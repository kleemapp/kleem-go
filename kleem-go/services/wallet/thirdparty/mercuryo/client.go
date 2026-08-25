package mercuryo

import (
	"github.com/kleemapp/kleem-go/services/wallet/thirdparty"
)

type Client struct {
	httpClient *thirdparty.HTTPClient
}

func NewClient() *Client {
	return &Client{
		httpClient: thirdparty.NewHTTPClient(),
	}
}
