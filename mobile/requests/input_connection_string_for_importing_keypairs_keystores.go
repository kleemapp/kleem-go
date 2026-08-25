package requests

import (
	"github.com/kleemapp/kleem-go/server/pairing"
)

type InputConnectionStringForImportingKeypairsKeystores struct {
	ConnectionString                  string                                     `json:"connectionString" validate:"required"`
	KeystoreFilesReceiverClientConfig *pairing.KeystoreFilesReceiverClientConfig `json:"keystoreFilesReceiverClientConfig" validate:"required"`
}

func (r *InputConnectionStringForImportingKeypairsKeystores) Validate() error {
	return pairing.ValidateStruct(r)
}
