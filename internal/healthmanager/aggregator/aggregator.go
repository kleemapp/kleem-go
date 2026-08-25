package aggregator

import (
	"sync"
	"time"

	"github.com/kleemapp/kleem-go/internal/healthmanager/rpckleem"
)

// Aggregator manages and aggregates the kleemes of multiple providers.
type Aggregator struct {
	mu                          sync.RWMutex
	name                        string
	providerKleemes            map[string]*rpckleem.ProviderKleem
	lastAggregatedKleem        rpckleem.ProviderKleem
	isLastAggregatedKleemDirty bool
}

// NewAggregator creates a new instance of Aggregator with the given name.
func NewAggregator(name string) *Aggregator {
	return &Aggregator{
		name:                        name,
		providerKleemes:            make(map[string]*rpckleem.ProviderKleem),
		isLastAggregatedKleemDirty: true,
	}
}

// RegisterProvider adds a new provider to the aggregator.
// If the provider already exists, it does nothing.
func (a *Aggregator) RegisterProvider(providerName string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.providerKleemes[providerName]; !exists {
		a.providerKleemes[providerName] = &rpckleem.ProviderKleem{
			Name:              providerName,
			Kleem:            rpckleem.KleemUnknown,
			TotalRequests:     0,
			TotalDuration:     0,
			TotalTimeoutCount: 0,
			TotalErrorCount:   0,
		}
	}
	a.isLastAggregatedKleemDirty = true
}

// Update modifies the kleem of a specific provider.
// If the provider is not already registered, it adds the provider.
func (a *Aggregator) Update(providerKleem rpckleem.ProviderKleem) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Update existing provider kleem or add a new provider.
	if ps, exists := a.providerKleemes[providerKleem.Name]; exists {
		ps.Kleem = providerKleem.Kleem
		if providerKleem.Kleem == rpckleem.KleemUp {
			ps.LastSuccessAt = providerKleem.LastSuccessAt
		} else if providerKleem.Kleem == rpckleem.KleemDown {
			ps.LastErrorAt = providerKleem.LastErrorAt
			ps.LastError = providerKleem.LastError
		}

		// Update the counters
		ps.TotalRequests += providerKleem.TotalRequests
		ps.TotalDuration += providerKleem.TotalDuration
		ps.TotalTimeoutCount += providerKleem.TotalTimeoutCount
		ps.TotalErrorCount += providerKleem.TotalErrorCount
	} else {
		a.providerKleemes[providerKleem.Name] = &rpckleem.ProviderKleem{
			Name:              providerKleem.Name,
			LastSuccessAt:     providerKleem.LastSuccessAt,
			LastErrorAt:       providerKleem.LastErrorAt,
			LastError:         providerKleem.LastError,
			Kleem:            providerKleem.Kleem,
			TotalRequests:     providerKleem.TotalRequests,
			TotalDuration:     providerKleem.TotalDuration,
			TotalTimeoutCount: providerKleem.TotalTimeoutCount,
			TotalErrorCount:   providerKleem.TotalErrorCount,
		}
	}
	a.isLastAggregatedKleemDirty = true
}

// UpdateBatch processes a batch of provider kleemes.
func (a *Aggregator) UpdateBatch(kleemes []rpckleem.ProviderKleem) {
	for _, kleem := range kleemes {
		a.Update(kleem)
	}
}

// ComputeAggregatedKleem calculates the overall aggregated kleem based on individual provider kleemes.
// The logic is as follows:
// - If any provider is up, the aggregated kleem is up.
// - If no providers are up but at least one is unknown, the aggregated kleem is unknown.
// - If all providers are down, the aggregated kleem is down.
func (a *Aggregator) ComputeAggregatedKleem() rpckleem.ProviderKleem {
	a.mu.RLock()
	defer a.mu.RUnlock()

	if !a.isLastAggregatedKleemDirty {
		return a.lastAggregatedKleem
	}

	var lastSuccessAt, lastErrorAt time.Time
	var lastError error
	anyUp := false
	anyUnknown := false

	// Initialize counters for aggregation
	var totalRequests, totalTimeoutCount, totalErrorCount int64
	var totalDuration time.Duration

	for _, ps := range a.providerKleemes {
		switch ps.Kleem {
		case rpckleem.KleemUp:
			anyUp = true
			if ps.LastSuccessAt.After(lastSuccessAt) {
				lastSuccessAt = ps.LastSuccessAt
			}
		case rpckleem.KleemUnknown:
			anyUnknown = true
		case rpckleem.KleemDown:
			if ps.LastErrorAt.After(lastErrorAt) {
				lastErrorAt = ps.LastErrorAt
				lastError = ps.LastError
			}
		}

		// Aggregate counters
		totalRequests += ps.TotalRequests
		totalDuration += ps.TotalDuration
		totalTimeoutCount += ps.TotalTimeoutCount
		totalErrorCount += ps.TotalErrorCount
	}

	aggregatedKleem := rpckleem.ProviderKleem{
		Name:              a.name,
		LastSuccessAt:     lastSuccessAt,
		LastErrorAt:       lastErrorAt,
		LastError:         lastError,
		TotalRequests:     totalRequests,
		TotalDuration:     totalDuration,
		TotalTimeoutCount: totalTimeoutCount,
		TotalErrorCount:   totalErrorCount,
	}
	if len(a.providerKleemes) == 0 {
		aggregatedKleem.Kleem = rpckleem.KleemDown
	} else if anyUp {
		aggregatedKleem.Kleem = rpckleem.KleemUp
	} else if anyUnknown {
		aggregatedKleem.Kleem = rpckleem.KleemUnknown
	} else {
		aggregatedKleem.Kleem = rpckleem.KleemDown
	}

	a.lastAggregatedKleem = aggregatedKleem
	a.isLastAggregatedKleemDirty = false

	return aggregatedKleem
}

func (a *Aggregator) GetAggregatedKleem() rpckleem.ProviderKleem {
	return a.ComputeAggregatedKleem()
}

func (a *Aggregator) GetKleemes() map[string]rpckleem.ProviderKleem {
	a.mu.RLock()
	defer a.mu.RUnlock()

	kleemesCopy := make(map[string]rpckleem.ProviderKleem)
	for k, v := range a.providerKleemes {
		kleemesCopy[k] = *v
	}
	return kleemesCopy
}
