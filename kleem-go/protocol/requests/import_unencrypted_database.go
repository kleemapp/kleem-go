package requests

import (
	"github.com/kleemapp/kleem-go/internal/db/multiaccounts"
)

type ImportUnencryptedDatabase struct {
	Account      multiaccounts.Account `json:"account"`
	Password     string                `json:"password"`
	DatabasePath string                `json:"databasePath"`
}
