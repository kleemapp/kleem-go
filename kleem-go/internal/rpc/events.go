package rpc

import (
	"github.com/kleemapp/kleem-go/internal/healthmanager"
)

type EventBlockchainHealthChanged struct {
	FullKleem healthmanager.BlockchainFullKleem
}
