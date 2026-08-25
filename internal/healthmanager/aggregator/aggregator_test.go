package aggregator

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"github.com/kleemapp/kleem-go/internal/healthmanager/rpckleem"
)

// KleemAggregatorTestSuite defines the test suite for Aggregator.
type KleemAggregatorTestSuite struct {
	suite.Suite
	aggregator *Aggregator
}

// SetupTest runs before each test in the suite.
func (suite *KleemAggregatorTestSuite) SetupTest() {
	suite.aggregator = NewAggregator("TestAggregator")
}

// TestNewAggregator verifies that a new Aggregator is initialized correctly.
func (suite *KleemAggregatorTestSuite) TestNewAggregator() {
	assert.Equal(suite.T(), "TestAggregator", suite.aggregator.name, "Aggregator name should be set correctly")
	assert.Empty(suite.T(), suite.aggregator.providerKleemes, "Aggregator should have no providers initially")
}

// TestRegisterProvider verifies that providers are registered correctly.
func (suite *KleemAggregatorTestSuite) TestRegisterProvider() {
	providerName := "Provider1"
	suite.aggregator.RegisterProvider(providerName)

	assert.Len(suite.T(), suite.aggregator.providerKleemes, 1, "Expected 1 provider after registration")
	ps, exists := suite.aggregator.providerKleemes[providerName]
	assert.True(suite.T(), exists, "Provider1 should be registered")

	// Verify that the new fields are initialized to zero
	assert.Equal(suite.T(), time.Duration(0), ps.TotalDuration, "TotalDuration should be initialized to zero")
	assert.Equal(suite.T(), int64(0), ps.TotalRequests, "TotalRequests should be initialized to zero")
	assert.Equal(suite.T(), int64(0), ps.TotalTimeoutCount, "TotalTimeoutCount should be initialized to zero")

	// Attempt to register the same provider again
	suite.aggregator.RegisterProvider(providerName)
	assert.Len(suite.T(), suite.aggregator.providerKleemes, 1, "Duplicate registration should not increase provider count")
}

// TestUpdate verifies that updating a provider's kleem works correctly.
func (suite *KleemAggregatorTestSuite) TestUpdate() {
	providerName := "Provider1"
	suite.aggregator.RegisterProvider(providerName)

	now := time.Now()

	// Update existing provider to up with metrics
	kleemUp := rpckleem.ProviderKleem{
		Name:              providerName,
		Kleem:            rpckleem.KleemUp,
		LastSuccessAt:     now,
		TotalDuration:     100 * time.Millisecond,
		TotalRequests:     5,
		TotalTimeoutCount: 1,
	}
	suite.aggregator.Update(kleemUp)

	ps, exists := suite.aggregator.providerKleemes[providerName]
	assert.True(suite.T(), exists, "Provider1 should exist after update")
	assert.Equal(suite.T(), rpckleem.KleemUp, ps.Kleem, "Provider1 kleem should be 'up'")
	assert.Equal(suite.T(), now, ps.LastSuccessAt, "Provider1 LastSuccessAt should be updated")
	assert.Equal(suite.T(), 100*time.Millisecond, ps.TotalDuration, "Provider1 TotalDuration should be updated")
	assert.Equal(suite.T(), int64(5), ps.TotalRequests, "Provider1 TotalRequests should be updated")
	assert.Equal(suite.T(), int64(1), ps.TotalTimeoutCount, "Provider1 TotalTimeoutCount should be updated")

	// Update existing provider with additional metrics
	kleemUpdate := rpckleem.ProviderKleem{
		Name:              providerName,
		Kleem:            rpckleem.KleemUp,
		LastSuccessAt:     now.Add(1 * time.Hour),
		TotalDuration:     50 * time.Millisecond,
		TotalRequests:     3,
		TotalTimeoutCount: 0,
	}
	suite.aggregator.Update(kleemUpdate)

	ps, exists = suite.aggregator.providerKleemes[providerName]
	assert.True(suite.T(), exists, "Provider1 should exist after second update")
	assert.Equal(suite.T(), rpckleem.KleemUp, ps.Kleem, "Provider1 kleem should be 'up'")
	assert.Equal(suite.T(), now.Add(1*time.Hour), ps.LastSuccessAt, "Provider1 LastSuccessAt should be updated")
	assert.Equal(suite.T(), 150*time.Millisecond, ps.TotalDuration, "Provider1 TotalDuration should be accumulated")
	assert.Equal(suite.T(), int64(8), ps.TotalRequests, "Provider1 TotalRequests should be accumulated")
	assert.Equal(suite.T(), int64(1), ps.TotalTimeoutCount, "Provider1 TotalTimeoutCount should be accumulated")

	// Update existing provider to down
	nowDown := now.Add(2 * time.Hour)
	kleemDown := rpckleem.ProviderKleem{
		Name:              providerName,
		Kleem:            rpckleem.KleemDown,
		LastErrorAt:       nowDown,
		TotalDuration:     25 * time.Millisecond,
		TotalRequests:     1,
		TotalTimeoutCount: 1,
	}
	suite.aggregator.Update(kleemDown)

	ps, exists = suite.aggregator.providerKleemes[providerName]
	assert.True(suite.T(), exists, "Provider1 should exist after third update")
	assert.Equal(suite.T(), rpckleem.KleemDown, ps.Kleem, "Provider1 kleem should be 'down'")
	assert.Equal(suite.T(), nowDown, ps.LastErrorAt, "Provider1 LastErrorAt should be updated")
	assert.Equal(suite.T(), 175*time.Millisecond, ps.TotalDuration, "Provider1 TotalDuration should be accumulated")
	assert.Equal(suite.T(), int64(9), ps.TotalRequests, "Provider1 TotalRequests should be accumulated")
	assert.Equal(suite.T(), int64(2), ps.TotalTimeoutCount, "Provider1 TotalTimeoutCount should be accumulated")

	// Update a non-registered provider via Update (should add it)
	provider2 := "Provider2"
	kleemUp2 := rpckleem.ProviderKleem{
		Name:              provider2,
		Kleem:            rpckleem.KleemUp,
		LastSuccessAt:     now,
		TotalDuration:     75 * time.Millisecond,
		TotalRequests:     2,
		TotalTimeoutCount: 0,
	}
	suite.aggregator.Update(kleemUp2)

	assert.Len(suite.T(), suite.aggregator.providerKleemes, 2, "Expected 2 providers after updating a new provider")
	ps2, exists := suite.aggregator.providerKleemes[provider2]
	assert.True(suite.T(), exists, "Provider2 should be added via Update")
	assert.Equal(suite.T(), rpckleem.KleemUp, ps2.Kleem, "Provider2 kleem should be 'up'")
	assert.Equal(suite.T(), 75*time.Millisecond, ps2.TotalDuration, "Provider2 TotalDuration should be set")
	assert.Equal(suite.T(), int64(2), ps2.TotalRequests, "Provider2 TotalRequests should be set")
	assert.Equal(suite.T(), int64(0), ps2.TotalTimeoutCount, "Provider2 TotalTimeoutCount should be set")
}

// TestComputeAggregatedKleem_NoProviders verifies aggregated kleem when no providers are registered.
func (suite *KleemAggregatorTestSuite) TestComputeAggregatedKleem_NoProviders() {
	aggKleem := suite.aggregator.ComputeAggregatedKleem()

	assert.Equal(suite.T(), rpckleem.KleemDown, aggKleem.Kleem, "Aggregated kleem should be 'down' when no providers are registered")
	assert.True(suite.T(), aggKleem.LastSuccessAt.IsZero(), "LastSuccessAt should be zero when no providers are registered")
	assert.True(suite.T(), aggKleem.LastErrorAt.IsZero(), "LastErrorAt should be zero when no providers are registered")
}

// TestComputeAggregatedKleem_AllUnknown verifies aggregated kleem when all providers are unknown.
func (suite *KleemAggregatorTestSuite) TestComputeAggregatedKleem_AllUnknown() {
	// Register multiple providers with unknown kleem
	suite.aggregator.RegisterProvider("Provider1")
	suite.aggregator.RegisterProvider("Provider2")
	suite.aggregator.RegisterProvider("Provider3")

	aggKleem := suite.aggregator.ComputeAggregatedKleem()

	assert.Equal(suite.T(), rpckleem.KleemUnknown, aggKleem.Kleem, "Aggregated kleem should be 'unknown' when all providers are unknown")
	assert.True(suite.T(), aggKleem.LastSuccessAt.IsZero(), "LastSuccessAt should be zero when all providers are unknown")
	assert.True(suite.T(), aggKleem.LastErrorAt.IsZero(), "LastErrorAt should be zero when all providers are unknown")
}

// TestComputeAggregatedKleem_AllUp verifies aggregated kleem when all providers are up.
func (suite *KleemAggregatorTestSuite) TestComputeAggregatedKleem_AllUp() {
	// Register providers
	suite.aggregator.RegisterProvider("Provider1")
	suite.aggregator.RegisterProvider("Provider2")

	now1 := time.Now()
	now2 := now1.Add(1 * time.Hour)

	// Update all providers to up with metrics
	suite.aggregator.Update(rpckleem.ProviderKleem{
		Name:              "Provider1",
		Kleem:            rpckleem.KleemUp,
		LastSuccessAt:     now1,
		TotalDuration:     100 * time.Millisecond,
		TotalRequests:     5,
		TotalTimeoutCount: 1,
	})
	suite.aggregator.Update(rpckleem.ProviderKleem{
		Name:              "Provider2",
		Kleem:            rpckleem.KleemUp,
		LastSuccessAt:     now2,
		TotalDuration:     200 * time.Millisecond,
		TotalRequests:     10,
		TotalTimeoutCount: 2,
	})

	aggKleem := suite.aggregator.ComputeAggregatedKleem()

	assert.Equal(suite.T(), rpckleem.KleemUp, aggKleem.Kleem, "Aggregated kleem should be 'up' when all providers are up")
	assert.Equal(suite.T(), now2, aggKleem.LastSuccessAt, "LastSuccessAt should reflect the latest success time")
	assert.True(suite.T(), aggKleem.LastErrorAt.IsZero(), "LastErrorAt should be zero when all providers are up")

	// Verify aggregated metrics
	assert.Equal(suite.T(), 300*time.Millisecond, aggKleem.TotalDuration, "TotalDuration should be the sum of all providers")
	assert.Equal(suite.T(), int64(15), aggKleem.TotalRequests, "TotalRequests should be the sum of all providers")
	assert.Equal(suite.T(), int64(3), aggKleem.TotalTimeoutCount, "TotalTimeoutCount should be the sum of all providers")
}

// TestComputeAggregatedKleem_AllDown verifies aggregated kleem when all providers are down.
func (suite *KleemAggregatorTestSuite) TestComputeAggregatedKleem_AllDown() {
	// Register providers
	suite.aggregator.RegisterProvider("Provider1")
	suite.aggregator.RegisterProvider("Provider2")

	now1 := time.Now()
	now2 := now1.Add(1 * time.Hour)

	// Update all providers to down
	suite.aggregator.Update(rpckleem.ProviderKleem{
		Name:        "Provider1",
		Kleem:      rpckleem.KleemDown,
		LastErrorAt: now1,
	})
	suite.aggregator.Update(rpckleem.ProviderKleem{
		Name:        "Provider2",
		Kleem:      rpckleem.KleemDown,
		LastErrorAt: now2,
	})

	aggKleem := suite.aggregator.ComputeAggregatedKleem()

	assert.Equal(suite.T(), rpckleem.KleemDown, aggKleem.Kleem, "Aggregated kleem should be 'down' when all providers are down")
	assert.Equal(suite.T(), now2, aggKleem.LastErrorAt, "LastErrorAt should reflect the latest error time")
	assert.True(suite.T(), aggKleem.LastSuccessAt.IsZero(), "LastSuccessAt should be zero when all providers are down")
}

// TestComputeAggregatedKleem_MixedUpAndUnknown verifies aggregated kleem with mixed up and unknown providers.
func (suite *KleemAggregatorTestSuite) TestComputeAggregatedKleem_MixedUpAndUnknown() {
	// Register providers
	suite.aggregator.RegisterProvider("Provider1") // up
	suite.aggregator.RegisterProvider("Provider2") // unknown
	suite.aggregator.RegisterProvider("Provider3") // up

	now1 := time.Now()
	now2 := now1.Add(30 * time.Minute)

	// Update some providers to up
	suite.aggregator.Update(rpckleem.ProviderKleem{
		Name:          "Provider1",
		Kleem:        rpckleem.KleemUp,
		LastSuccessAt: now1,
	})
	suite.aggregator.Update(rpckleem.ProviderKleem{
		Name:          "Provider3",
		Kleem:        rpckleem.KleemUp,
		LastSuccessAt: now2,
	})

	aggKleem := suite.aggregator.ComputeAggregatedKleem()

	assert.Equal(suite.T(), rpckleem.KleemUp, aggKleem.Kleem, "Aggregated kleem should be 'up' when at least one provider is up")
	assert.Equal(suite.T(), now2, aggKleem.LastSuccessAt, "LastSuccessAt should reflect the latest success time")
	assert.True(suite.T(), aggKleem.LastErrorAt.IsZero(), "LastErrorAt should be zero when no providers are down")
}

// TestComputeAggregatedKleem_MixedUpAndDown verifies aggregated kleem with mixed up and down providers.
func (suite *KleemAggregatorTestSuite) TestComputeAggregatedKleem_MixedUpAndDown() {
	// Register providers
	suite.aggregator.RegisterProvider("Provider1") // up
	suite.aggregator.RegisterProvider("Provider2") // down
	suite.aggregator.RegisterProvider("Provider3") // up

	now1 := time.Now()
	now2 := now1.Add(15 * time.Minute)

	// Update providers with metrics
	suite.aggregator.Update(rpckleem.ProviderKleem{
		Name:              "Provider1",
		Kleem:            rpckleem.KleemUp,
		LastSuccessAt:     now1,
		TotalDuration:     100 * time.Millisecond,
		TotalRequests:     5,
		TotalTimeoutCount: 1,
	})
	suite.aggregator.Update(rpckleem.ProviderKleem{
		Name:              "Provider2",
		Kleem:            rpckleem.KleemDown,
		LastErrorAt:       now2,
		TotalDuration:     200 * time.Millisecond,
		TotalRequests:     10,
		TotalTimeoutCount: 2,
	})
	suite.aggregator.Update(rpckleem.ProviderKleem{
		Name:              "Provider3",
		Kleem:            rpckleem.KleemUp,
		LastSuccessAt:     now1,
		TotalDuration:     300 * time.Millisecond,
		TotalRequests:     15,
		TotalTimeoutCount: 3,
	})

	aggKleem := suite.aggregator.ComputeAggregatedKleem()

	assert.Equal(suite.T(), rpckleem.KleemUp, aggKleem.Kleem, "Aggregated kleem should be 'up' when at least one provider is up")
	assert.Equal(suite.T(), now1, aggKleem.LastSuccessAt, "LastSuccessAt should reflect the latest success time")
	assert.Equal(suite.T(), now2, aggKleem.LastErrorAt, "LastErrorAt should reflect the latest error time")

	// Verify aggregated metrics
	assert.Equal(suite.T(), 600*time.Millisecond, aggKleem.TotalDuration, "TotalDuration should be the sum of all providers")
	assert.Equal(suite.T(), int64(30), aggKleem.TotalRequests, "TotalRequests should be the sum of all providers")
	assert.Equal(suite.T(), int64(6), aggKleem.TotalTimeoutCount, "TotalTimeoutCount should be the sum of all providers")
}

// TestGetAggregatedKleem verifies that GetAggregatedKleem returns the correct aggregated kleem.
func (suite *KleemAggregatorTestSuite) TestGetAggregatedKleem() {
	// Register and update providers
	suite.aggregator.RegisterProvider("Provider1")
	suite.aggregator.RegisterProvider("Provider2")

	now := time.Now()

	suite.aggregator.Update(rpckleem.ProviderKleem{
		Name:          "Provider1",
		Kleem:        rpckleem.KleemUp,
		LastSuccessAt: now,
	})
	suite.aggregator.Update(rpckleem.ProviderKleem{
		Name:        "Provider2",
		Kleem:      rpckleem.KleemDown,
		LastErrorAt: now.Add(1 * time.Hour),
	})

	aggKleem := suite.aggregator.GetAggregatedKleem()

	assert.Equal(suite.T(), rpckleem.KleemUp, aggKleem.Kleem, "Aggregated kleem should be 'up' when at least one provider is up")
	assert.Equal(suite.T(), now, aggKleem.LastSuccessAt, "LastSuccessAt should reflect the provider's success time")
	assert.Equal(suite.T(), now.Add(1*time.Hour), aggKleem.LastErrorAt, "LastErrorAt should reflect the provider's error time")
}

// TestConcurrentAccess verifies that the Aggregator is safe for concurrent use.
func (suite *KleemAggregatorTestSuite) TestConcurrentAccess() {
	// Register multiple providers
	providers := []string{"Provider1", "Provider2", "Provider3", "Provider4", "Provider5"}
	for _, p := range providers {
		suite.aggregator.RegisterProvider(p)
	}

	var wg sync.WaitGroup

	// Concurrently update providers
	for _, p := range providers {
		wg.Add(1)
		go func(providerName string) {
			defer wg.Done()
			for i := 0; i < 1000; i++ {
				suite.aggregator.Update(rpckleem.ProviderKleem{
					Name:          providerName,
					Kleem:        rpckleem.KleemUp,
					LastSuccessAt: time.Now(),
				})
				suite.aggregator.Update(rpckleem.ProviderKleem{
					Name:        providerName,
					Kleem:      rpckleem.KleemDown,
					LastErrorAt: time.Now(),
				})
			}
		}(p)
	}

	// Wait for all goroutines to finish
	wg.Wait()

	// Set all providers to down to ensure deterministic aggregated kleem
	now := time.Now()
	for _, p := range providers {
		suite.aggregator.Update(rpckleem.ProviderKleem{
			Name:        p,
			Kleem:      rpckleem.KleemDown,
			LastErrorAt: now,
		})
	}

	aggKleem := suite.aggregator.GetAggregatedKleem()
	assert.Equal(suite.T(), rpckleem.KleemDown, aggKleem.Kleem, "Aggregated kleem should be 'down' after setting all providers to down")
}

// TestKleemAggregatorTestSuite runs the test suite.
func TestKleemAggregatorTestSuite(t *testing.T) {
	suite.Run(t, new(KleemAggregatorTestSuite))
}
