package wallet

import (
	"github.com/kleemapp/kleem-go/services/wallet/thirdparty"
	"github.com/kleemapp/kleem-go/services/wallet/thirdparty/decoder/fourbyte"
	"github.com/kleemapp/kleem-go/services/wallet/thirdparty/decoder/fourbytegithub"
)

type Decoder struct {
	Main     *fourbytegithub.Client
	Fallback *fourbyte.Client
}

func NewDecoder() *Decoder {
	return &Decoder{
		Main:     fourbytegithub.NewClient(),
		Fallback: fourbyte.NewClient(),
	}
}

func (d *Decoder) Decode(data string) (*thirdparty.DataParsed, error) {
	parsed, err := d.Main.Run(data)
	if err == nil {
		return parsed, nil
	}

	return d.Fallback.Run(data)
}
