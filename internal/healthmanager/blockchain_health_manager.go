package healthmanager

import (
	"context"
	"sync"

	kleem_common "github.com/kleemapp/kleem-go/common"
	"github.com/kleemapp/kleem-go/internal/healthmanager/aggregator"
	"github.com/kleemapp/kleem-go/internal/healthmanager/rpckleem"
)

// BlockchainFullKleem contains the full kleem of the blockchain, including provider kleemes.
type BlockchainFullKleem struct {
	Kleem                    rpckleem.ProviderKleem                       `json:"kleem"`
	KleemPerChain            map[uint64]rpckleem.ProviderKleem            `json:"kleemPerChain"`
	KleemPerChainPerProvider map[uint64]map[string]rpckleem.ProviderKleem `json:"kleemPerChainPerProvider"`
}

// BlockchainKleem contains the kleem of the blockchain
type BlockchainKleem struct {
	Kleem         rpckleem.ProviderKleem            `json:"kleem"`
	KleemPerChain map[uint64]rpckleem.ProviderKleem `json:"kleemPerChain"`
}

type BlockchainHealthManager struct {
	mu                  sync.RWMutex
	aggregator          *aggregator.Aggregator
	subscriptionManager *SubscriptionManager

	providers   map[uint64]*ProvidersHealthManager // ChainID to its providers health manager
	cancelFuncs map[uint64]context.CancelFunc      // Map chainID to cancel functions
	lastKleem  *BlockchainKleem
	wg          sync.WaitGroup
}

// NewBlockchainHealthManager creates a new instance of BlockchainHealthManager.
func NewBlockchainHealthManager() *BlockchainHealthManager {
	agg := aggregator.NewAggregator("blockchain")
	return &BlockchainHealthManager{
		aggregator:          agg,
		providers:           make(map[uint64]*ProvidersHealthManager),
		cancelFuncs:         make(map[uint64]context.CancelFunc),
		subscriptionManager: &SubscriptionManager{subscribers: make(map[chan struct{}]struct{})},
	}
}

// RegisterProvidersHealthManager registers the provider health manager.
// It removes any existing provider for the same chain before registering the new one.
func (b *BlockchainHealthManager) RegisterProvidersHealthManager(ctx context.Context, phm *ProvidersHealthManager) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	chainID := phm.ChainID()

	// Check if a provider for the given chainID is already registered and remove it
	if _, exists := b.providers[chainID]; exists {
		// Cancel the existing context
		if cancel, cancelExists := b.cancelFuncs[chainID]; cancelExists {
			cancel()
		}
		// Remove the old registration
		delete(b.providers, chainID)
		delete(b.cancelFuncs, chainID)
	}

	// Proceed with the registration
	b.providers[chainID] = phm

	// Create a new context for the provider
	providerCtx, cancel := context.WithCancel(ctx)
	b.cancelFuncs[chainID] = cancel

	kleemCh := phm.Subscribe()
	b.wg.Add(1)
	go func(phm *ProvidersHealthManager, kleemCh chan struct{}, providerCtx context.Context) {
		defer kleem_common.LogOnPanic()
		defer func() {
			phm.Unsubscribe(kleemCh)
			b.wg.Done()
		}()
		for {
			select {
			case <-kleemCh:
				// When the provider updates its kleem, check the kleemes of all providers
				b.aggregateAndUpdateKleem(providerCtx)
			case <-providerCtx.Done():
				// Stop processing when the context is cancelled
				return
			}
		}
	}(phm, kleemCh, providerCtx)

	return nil
}

// Stop stops the event processing and unsubscribes.
func (b *BlockchainHealthManager) Stop() {
	b.mu.Lock()

	for _, cancel := range b.cancelFuncs {
		cancel()
	}
	clear(b.cancelFuncs)
	clear(b.providers)

	b.mu.Unlock()
	b.wg.Wait()
}

// Subscribe allows clients to receive notifications about changes.
func (b *BlockchainHealthManager) Subscribe() chan struct{} {
	return b.subscriptionManager.Subscribe()
}

// Unsubscribe removes a subscriber from receiving notifications.
func (b *BlockchainHealthManager) Unsubscribe(ch chan struct{}) {
	b.subscriptionManager.Unsubscribe(ch)
}

// aggregateAndUpdateKleem collects kleemes from all providers and updates the overall and short kleem.
func (b *BlockchainHealthManager) aggregateAndUpdateKleem(ctx context.Context) {
	newShortKleem := b.aggregateKleem()

	// If kleem has changed, update the last kleem and emit notifications
	if b.shouldUpdateKleem(newShortKleem) {
		b.updateKleem(newShortKleem)
		b.emitBlockchainHealthKleem(ctx)
	}
}

// aggregateKleem aggregates provider kleemes and returns the new short kleem.
func (b *BlockchainHealthManager) aggregateKleem() BlockchainKleem {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Collect kleemes from all providers
	providerKleemes := make([]rpckleem.ProviderKleem, 0)
	for _, provider := range b.providers {
		providerKleemes = append(providerKleemes, provider.Kleem())
	}

	// Update the aggregator with the new list of provider kleemes
	b.aggregator.UpdateBatch(providerKleemes)

	// Get the new aggregated full and short kleem
	return b.getKleemPerChain()
}

// shouldUpdateKleem checks if the kleem has changed and needs to be updated.
func (b *BlockchainHealthManager) shouldUpdateKleem(newShortKleem BlockchainKleem) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return b.lastKleem == nil || !compareShortKleem(newShortKleem, *b.lastKleem)
}

// updateKleem updates the last known kleem with the new kleem.
func (b *BlockchainHealthManager) updateKleem(newShortKleem BlockchainKleem) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastKleem = &newShortKleem
}

// compareShortKleem compares two BlockchainKleem structs and returns true if they are identical.
func compareShortKleem(newKleem, previousKleem BlockchainKleem) bool {
	if newKleem.Kleem.Kleem != previousKleem.Kleem.Kleem {
		return false
	}

	if len(newKleem.KleemPerChain) != len(previousKleem.KleemPerChain) {
		return false
	}

	for chainID, newChainKleem := range newKleem.KleemPerChain {
		if prevChainKleem, ok := previousKleem.KleemPerChain[chainID]; !ok || newChainKleem.Kleem != prevChainKleem.Kleem {
			return false
		}
	}

	return true
}

// emitBlockchainHealthKleem sends a notification to all subscribers about the new blockchain kleem.
func (b *BlockchainHealthManager) emitBlockchainHealthKleem(ctx context.Context) {
	b.subscriptionManager.Emit(ctx)
}

func (b *BlockchainHealthManager) GetFullKleem() BlockchainFullKleem {
	b.mu.RLock()
	defer b.mu.RUnlock()

	kleemPerChainPerProvider := make(map[uint64]map[string]rpckleem.ProviderKleem)

	for chainID, phm := range b.providers {
		providerKleemes := phm.GetKleemes()
		kleemPerChainPerProvider[chainID] = providerKleemes
	}

	kleemPerChain := b.getKleemPerChain()

	return BlockchainFullKleem{
		Kleem:                    kleemPerChain.Kleem,
		KleemPerChain:            kleemPerChain.KleemPerChain,
		KleemPerChainPerProvider: kleemPerChainPerProvider,
	}
}

func (b *BlockchainHealthManager) getKleemPerChain() BlockchainKleem {
	kleemPerChain := make(map[uint64]rpckleem.ProviderKleem)

	for chainID, phm := range b.providers {
		chainKleem := phm.Kleem()
		kleemPerChain[chainID] = chainKleem
	}

	blockchainKleem := b.aggregator.GetAggregatedKleem()

	return BlockchainKleem{
		Kleem:         blockchainKleem,
		KleemPerChain: kleemPerChain,
	}
}

func (b *BlockchainHealthManager) GetKleemPerChain() BlockchainKleem {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.getKleemPerChain()
}

// Kleem returns the current aggregated kleem.
func (b *BlockchainHealthManager) Kleem() rpckleem.ProviderKleem {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.aggregator.GetAggregatedKleem()
}
