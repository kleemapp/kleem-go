package requests

import (
	"github.com/kleemapp/kleem-go/server/pairing"
)

type InputConnectionStringForBootstrappingAnotherDevice struct {
	ConnectionString   string                      `json:"connectionString" validate:"required"`
	SenderClientConfig *pairing.SenderClientConfig `json:"senderClientConfig" validate:"required"`
}

func (r *InputConnectionStringForBootstrappingAnotherDevice) Validate() error {
	return pairing.ValidateStruct(r)
}
