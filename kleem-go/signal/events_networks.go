package signal

import (
	"github.com/kleemapp/kleem-go/internal/healthmanager"
)

const (
	EventNetworksBlockchainHealthChanged = "networks.blockchainHealthChanged"
)

// BlockchainHealthChangedSignal is triggered when the rpc client for some blockchain goes up/down.
type BlockchainHealthChangedSignal healthmanager.BlockchainFullKleem

func SendNetworksBlockchainHealthChanged(kleem healthmanager.BlockchainFullKleem) {
	send(EventNetworksBlockchainHealthChanged, BlockchainHealthChangedSignal(kleem))
}
