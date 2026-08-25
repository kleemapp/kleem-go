package types

import (
	cryptotypes "github.com/kleemapp/kleem-go/internal/crypto/types"
)

type HandleMessageResponse struct {
	Messages        []*Message
	AckedMessageIDs []cryptotypes.HexBytes
}
