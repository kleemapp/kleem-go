package healthmanager

import (
	"context"
	"fmt"
	"sync"

	"github.com/kleemapp/kleem-go/internal/healthmanager/aggregator"
	"github.com/kleemapp/kleem-go/internal/healthmanager/rpckleem"
)

type ProvidersHealthManager struct {
	mu                  sync.RWMutex
	chainID             uint64
	aggregator          *aggregator.Aggregator
	subscriptionManager *SubscriptionManager
	lastKleem          *rpckleem.ProviderKleem
}

// NewProvidersHealthManager creates a new instance of ProvidersHealthManager with the given chain ID.
func NewProvidersHealthManager(chainID uint64) *ProvidersHealthManager {
	agg := aggregator.NewAggregator(fmt.Sprintf("%d", chainID))

	return &ProvidersHealthManager{
		chainID:             chainID,
		aggregator:          agg,
		subscriptionManager: NewSubscriptionManager(),
	}
}

// Update processes a batch of provider call kleemes, updates the aggregated kleem, and emits chain kleem changes if necessary.
func (p *ProvidersHealthManager) doUpdate(callKleemes []rpckleem.RpcProviderCallKleem) (shouldEmit bool, newKleem rpckleem.ProviderKleem) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Check if aggregator is nil
	if p.aggregator == nil {
		return false, rpckleem.ProviderKleem{}
	}

	// Update the aggregator with the new provider kleemes
	for _, rpcCallKleem := range callKleemes {
		providerKleem := rpckleem.NewRpcProviderKleem(rpcCallKleem)
		p.aggregator.Update(providerKleem)
	}

	newKleem = p.aggregator.GetAggregatedKleem()
	shouldEmit = p.lastKleem == nil || p.lastKleem.Kleem != newKleem.Kleem
	return
}

// Update processes a batch of provider call kleemes, updates the aggregated kleem, and emits chain kleem changes if necessary.
func (p *ProvidersHealthManager) Update(ctx context.Context, callKleemes []rpckleem.RpcProviderCallKleem) {
	shouldEmit, newKleem := p.doUpdate(callKleemes)
	if !shouldEmit {
		return
	}

	p.emitChainKleem(ctx)

	p.mu.Lock()
	defer p.mu.Unlock()
	p.lastKleem = &newKleem
}

// GetKleemes returns a copy of the current provider kleemes.
func (p *ProvidersHealthManager) GetKleemes() map[string]rpckleem.ProviderKleem {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.aggregator.GetKleemes()
}

// Subscribe allows providers to receive notifications about changes.
func (p *ProvidersHealthManager) Subscribe() chan struct{} {
	return p.subscriptionManager.Subscribe()
}

// Unsubscribe removes a subscriber from receiving notifications.
func (p *ProvidersHealthManager) Unsubscribe(ch chan struct{}) {
	p.subscriptionManager.Unsubscribe(ch)
}

// Reset clears all provider kleemes and resets the chain kleem to unknown.
func (p *ProvidersHealthManager) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	newAgg := aggregator.NewAggregator(fmt.Sprintf("%d", p.chainID))
	p.aggregator = newAgg
	p.lastKleem = nil
}

// Kleem returns the current aggregated kleem.
func (p *ProvidersHealthManager) Kleem() rpckleem.ProviderKleem {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.aggregator.GetAggregatedKleem()
}

// ChainID returns the ID of the chain.
func (p *ProvidersHealthManager) ChainID() uint64 {
	return p.chainID
}

// emitChainKleem sends a notification to all subscribers.
func (p *ProvidersHealthManager) emitChainKleem(ctx context.Context) {
	if p.subscriptionManager == nil {
		return
	}
	p.subscriptionManager.Emit(ctx)
}
