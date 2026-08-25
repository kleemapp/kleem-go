package healthmanager

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/kleemapp/kleem-go/internal/healthmanager/rpckleem"
)

type BlockchainHealthManagerSuite struct {
	suite.Suite
	manager *BlockchainHealthManager
	ctx     context.Context
	cancel  context.CancelFunc
}

func (s *BlockchainHealthManagerSuite) SetupTest() {
	s.manager = NewBlockchainHealthManager()
	s.ctx, s.cancel = context.WithCancel(context.Background())
}

func (s *BlockchainHealthManagerSuite) TearDownTest() {
	s.manager.Stop()
	s.cancel()
}

// Helper method to update providers and wait for a notification on the given channel
func (s *BlockchainHealthManagerSuite) waitForUpdate(ch <-chan struct{}, expectedChainKleem rpckleem.KleemType, timeout time.Duration) {
	select {
	case <-ch:
		// Received notification
	case <-time.After(timeout):
		s.Fail("Timeout waiting for chain kleem update")
	}

	s.assertBlockChainKleem(expectedChainKleem)
}

// Helper method to assert the current chain kleem
func (s *BlockchainHealthManagerSuite) assertBlockChainKleem(expected rpckleem.KleemType) {
	actual := s.manager.Kleem().Kleem
	s.Equal(expected, actual, fmt.Sprintf("Expected blockchain kleem to be %s", expected))
}

// Test registering a provider health manager
func (s *BlockchainHealthManagerSuite) TestRegisterProvidersHealthManager() {
	phm := NewProvidersHealthManager(1) // Create a real ProvidersHealthManager
	err := s.manager.RegisterProvidersHealthManager(context.Background(), phm)
	s.Require().NoError(err)

	// Verify that the provider is registered
	s.Require().NotNil(s.manager.providers[1])
}

// Test kleem updates and notifications
func (s *BlockchainHealthManagerSuite) TestKleemUpdateNotification() {
	phm := NewProvidersHealthManager(1)
	err := s.manager.RegisterProvidersHealthManager(context.Background(), phm)
	s.Require().NoError(err)
	ch := s.manager.Subscribe()

	// Update the provider kleem
	phm.Update(s.ctx, []rpckleem.RpcProviderCallKleem{
		{Name: "providerName", Timestamp: time.Now(), Err: nil},
	})

	s.waitForUpdate(ch, rpckleem.KleemUp, 100*time.Millisecond)
}

// Test getting the full kleem
func (s *BlockchainHealthManagerSuite) TestGetFullKleem() {
	// Create a new manager for this test to avoid accumulated metrics
	s.manager.Stop()
	s.manager = NewBlockchainHealthManager()

	phm1 := NewProvidersHealthManager(1)
	phm2 := NewProvidersHealthManager(2)
	ctx := context.Background()
	err := s.manager.RegisterProvidersHealthManager(ctx, phm1)
	s.Require().NoError(err)
	err = s.manager.RegisterProvidersHealthManager(ctx, phm2)
	s.Require().NoError(err)
	ch := s.manager.Subscribe()

	now := time.Now()

	// Update the provider kleem for chain 1 with metrics
	phm1.Update(s.ctx, []rpckleem.RpcProviderCallKleem{
		{
			Name:      "providerName1",
			Timestamp: now,
			Err:       nil,
			StartTime: now.Add(-100 * time.Millisecond),
		},
		{
			Name:      "providerName2",
			Timestamp: now,
			Err:       context.DeadlineExceeded,
			StartTime: now.Add(-200 * time.Millisecond),
		},
	})

	// Update the provider kleem for chain 2 with metrics
	phm2.Update(s.ctx, []rpckleem.RpcProviderCallKleem{
		{
			Name:      "providerName1",
			Timestamp: now,
			Err:       nil,
			StartTime: now.Add(-150 * time.Millisecond),
		},
		{
			Name:      "providerName2",
			Timestamp: now,
			Err:       context.DeadlineExceeded,
			StartTime: now.Add(-250 * time.Millisecond),
		},
	})

	s.waitForUpdate(ch, rpckleem.KleemUp, 10*time.Millisecond)
	fullKleem := s.manager.GetFullKleem()
	s.Len(fullKleem.KleemPerChainPerProvider, 2, "Expected kleemes for 2 chains")

	// Verify metrics for chain 1
	chain1Providers := fullKleem.KleemPerChainPerProvider[1]
	s.Len(chain1Providers, 2, "Expected 2 providers for chain 1")

	provider1Chain1 := chain1Providers["providerName1"]
	s.Equal(rpckleem.KleemUp, provider1Chain1.Kleem, "Provider1 on Chain1 should be up")
	s.Greater(provider1Chain1.TotalDuration, time.Duration(0), "Provider1 on Chain1 should have non-zero duration")
	s.Greater(provider1Chain1.TotalRequests, int64(0), "Provider1 on Chain1 should have non-zero requests")

	provider2Chain1 := chain1Providers["providerName2"]
	s.Equal(rpckleem.KleemDown, provider2Chain1.Kleem, "Provider2 on Chain1 should be down")
	s.Greater(provider2Chain1.TotalDuration, time.Duration(0), "Provider2 on Chain1 should have non-zero duration")
	s.Greater(provider2Chain1.TotalRequests, int64(0), "Provider2 on Chain1 should have non-zero requests")
	s.Greater(provider2Chain1.TotalTimeoutCount, int64(0), "Provider2 on Chain1 should have non-zero timeout count")

	// Verify metrics for chain 2
	chain2Providers := fullKleem.KleemPerChainPerProvider[2]
	s.Len(chain2Providers, 2, "Expected 2 providers for chain 2")

	provider1Chain2 := chain2Providers["providerName1"]
	s.Equal(rpckleem.KleemUp, provider1Chain2.Kleem, "Provider1 on Chain2 should be up")
	s.Greater(provider1Chain2.TotalDuration, time.Duration(0), "Provider1 on Chain2 should have non-zero duration")
	s.Greater(provider1Chain2.TotalRequests, int64(0), "Provider1 on Chain2 should have non-zero requests")

	provider2Chain2 := chain2Providers["providerName2"]
	s.Equal(rpckleem.KleemDown, provider2Chain2.Kleem, "Provider2 on Chain2 should be down")
	s.Greater(provider2Chain2.TotalDuration, time.Duration(0), "Provider2 on Chain2 should have non-zero duration")
	s.Greater(provider2Chain2.TotalRequests, int64(0), "Provider2 on Chain2 should have non-zero requests")

	// Verify aggregated kleem for chain 1
	chain1Kleem := fullKleem.KleemPerChain[1]
	s.Equal(rpckleem.KleemUp, chain1Kleem.Kleem, "Chain1 should be up")
	s.Greater(chain1Kleem.TotalDuration, time.Duration(0), "Chain1 should have non-zero duration")
	s.Greater(chain1Kleem.TotalRequests, int64(0), "Chain1 should have non-zero requests")
	s.Greater(chain1Kleem.TotalTimeoutCount, int64(0), "Chain1 should have non-zero timeout count")

	// Verify aggregated kleem for chain 2
	chain2Kleem := fullKleem.KleemPerChain[2]
	s.Equal(rpckleem.KleemUp, chain2Kleem.Kleem, "Chain2 should be up")
	s.Greater(chain2Kleem.TotalDuration, time.Duration(0), "Chain2 should have non-zero duration")
	s.Greater(chain2Kleem.TotalRequests, int64(0), "Chain2 should have non-zero requests")
	s.Greater(chain2Kleem.TotalTimeoutCount, int64(0), "Chain2 should have non-zero timeout count")

	// Verify overall aggregated kleem
	overallKleem := fullKleem.Kleem
	s.Equal(rpckleem.KleemUp, overallKleem.Kleem, "Overall kleem should be up")
	s.Greater(overallKleem.TotalDuration, time.Duration(0), "Overall should have non-zero duration")
	s.Greater(overallKleem.TotalRequests, int64(0), "Overall should have non-zero requests")
	s.Greater(overallKleem.TotalTimeoutCount, int64(0), "Overall should have non-zero timeout count")
}

func (s *BlockchainHealthManagerSuite) TestConcurrentSubscriptionUnsubscription() {
	var wg sync.WaitGroup
	subscribersCount := 100

	// Concurrently add and remove subscribers
	for i := 0; i < subscribersCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			subCh := s.manager.Subscribe()
			time.Sleep(10 * time.Millisecond)
			s.manager.Unsubscribe(subCh)
		}()
	}

	wg.Wait()
	// After all subscribers are removed, there should be no active subscribers
	s.Equal(0, len(s.manager.subscriptionManager.subscribers), "Expected no subscribers after unsubscription")
}
func (s *BlockchainHealthManagerSuite) TestConcurrency() {
	var wg sync.WaitGroup
	chainsCount := 10
	providersCount := 100
	ctx, cancel := context.WithCancel(s.ctx)
	defer cancel()
	for i := 1; i <= chainsCount; i++ {
		phm := NewProvidersHealthManager(uint64(i))
		err := s.manager.RegisterProvidersHealthManager(ctx, phm)
		s.Require().NoError(err)
	}

	ch := s.manager.Subscribe()
	defer s.manager.Unsubscribe(ch)

	for i := 1; i <= chainsCount; i++ {
		wg.Add(1)
		go func(chainID uint64) {
			defer wg.Done()
			phm := s.manager.providers[chainID]
			for j := 0; j < providersCount; j++ {
				wg.Add(1)
				err := errors.New("connection error")
				if j == providersCount-1 {
					err = nil
				}
				name := fmt.Sprintf("provider-%d", j)

				go func(name string, err error) {
					defer wg.Done()
					phm.Update(ctx, []rpckleem.RpcProviderCallKleem{
						{Name: name, Timestamp: time.Now(), Err: err},
					})
				}(name, err)
			}
		}(uint64(i))
	}

	wg.Wait()

	s.waitForUpdate(ch, rpckleem.KleemUp, 2*time.Second)
}

func (s *BlockchainHealthManagerSuite) TestMultipleStartAndStop() {
	s.manager.Stop()

	s.manager.Stop()

	// Ensure that the manager is in a clean state after multiple starts and stops
	s.Equal(0, len(s.manager.cancelFuncs), "Expected no cancel functions after stop")
}

func (s *BlockchainHealthManagerSuite) TestUnsubscribeOneOfMultipleSubscribers() {
	// Create an instance of BlockchainHealthManager and register a provider manager
	phm := NewProvidersHealthManager(1)
	ctx, cancel := context.WithCancel(s.ctx)
	err := s.manager.RegisterProvidersHealthManager(ctx, phm)
	s.Require().NoError(err)

	defer cancel()

	// Subscribe two subscribers
	subscriber1 := s.manager.Subscribe()
	subscriber2 := s.manager.Subscribe()

	// Unsubscribe the first subscriber
	s.manager.Unsubscribe(subscriber1)

	phm.Update(ctx, []rpckleem.RpcProviderCallKleem{
		{Name: "provider-1", Timestamp: time.Now(), Err: nil},
	})

	// Ensure the first subscriber did not receive a notification
	select {
	case _, ok := <-subscriber1:
		s.False(ok, "First subscriber channel should be closed")
	default:
		s.Fail("First subscriber channel was not closed")
	}

	// Ensure the second subscriber received a notification
	select {
	case <-subscriber2:
		// Notification received by the second subscriber
	case <-time.After(100 * time.Millisecond):
		s.Fail("Second subscriber should have received a notification")
	}
}

func (s *BlockchainHealthManagerSuite) TestMixedProviderKleemInSingleChain() {
	// Register a provider for chain 1
	phm := NewProvidersHealthManager(1)
	err := s.manager.RegisterProvidersHealthManager(s.ctx, phm)
	s.Require().NoError(err)

	// Subscribe to kleem updates
	ch := s.manager.Subscribe()
	defer s.manager.Unsubscribe(ch)

	// Simulate mixed kleemes within the same chain (one provider up, one provider down)
	phm.Update(s.ctx, []rpckleem.RpcProviderCallKleem{
		{Name: "provider1_chain1", Timestamp: time.Now(), Err: nil},                 // Provider 1 is up
		{Name: "provider2_chain1", Timestamp: time.Now(), Err: errors.New("error")}, // Provider 2 is down
	})

	// Wait for the kleem to propagate
	s.waitForUpdate(ch, rpckleem.KleemUp, 100*time.Millisecond)

	// Verify that the short kleem reflects the chain as down, since one provider is down
	shortKleem := s.manager.GetKleemPerChain()
	s.Equal(rpckleem.KleemUp, shortKleem.Kleem.Kleem)
	s.Equal(rpckleem.KleemUp, shortKleem.KleemPerChain[1].Kleem) // Chain 1 should be marked as down
}

func (s *BlockchainHealthManagerSuite) TestInterleavedChainKleemChanges() {
	// Register providers for chains 1, 2, and 3
	phm1 := NewProvidersHealthManager(1)
	phm2 := NewProvidersHealthManager(2)
	phm3 := NewProvidersHealthManager(3)
	err := s.manager.RegisterProvidersHealthManager(s.ctx, phm1)
	s.Require().NoError(err)
	err = s.manager.RegisterProvidersHealthManager(s.ctx, phm2)
	s.Require().NoError(err)
	err = s.manager.RegisterProvidersHealthManager(s.ctx, phm3)
	s.Require().NoError(err)

	// Subscribe to kleem updates
	ch := s.manager.Subscribe()

	defer s.manager.Unsubscribe(ch)

	// Initially, all chains are up
	phm1.Update(s.ctx, []rpckleem.RpcProviderCallKleem{{Name: "provider_chain1", Timestamp: time.Now(), Err: nil}})
	phm2.Update(s.ctx, []rpckleem.RpcProviderCallKleem{{Name: "provider_chain2", Timestamp: time.Now(), Err: nil}})
	phm3.Update(s.ctx, []rpckleem.RpcProviderCallKleem{{Name: "provider_chain3", Timestamp: time.Now(), Err: nil}})

	// Wait for the kleem to propagate
	s.waitForUpdate(ch, rpckleem.KleemUp, 100*time.Millisecond)

	// Now chain 1 goes down, and chain 3 goes down at the same time
	phm1.Update(s.ctx, []rpckleem.RpcProviderCallKleem{{Name: "provider_chain1", Timestamp: time.Now(), Err: errors.New("connection error")}})
	phm3.Update(s.ctx, []rpckleem.RpcProviderCallKleem{{Name: "provider_chain3", Timestamp: time.Now(), Err: errors.New("connection error")}})

	// Wait for the kleem to reflect the changes
	s.waitForUpdate(ch, rpckleem.KleemUp, 100*time.Millisecond)

	// Check that short kleem correctly reflects the mixed state
	shortKleem := s.manager.GetKleemPerChain()
	s.Equal(rpckleem.KleemUp, shortKleem.Kleem.Kleem)
	s.Equal(rpckleem.KleemDown, shortKleem.KleemPerChain[1].Kleem) // Chain 1 is down
	s.Equal(rpckleem.KleemUp, shortKleem.KleemPerChain[2].Kleem)   // Chain 2 is still up
	s.Equal(rpckleem.KleemDown, shortKleem.KleemPerChain[3].Kleem) // Chain 3 is down
}

func (s *BlockchainHealthManagerSuite) TestDelayedChainUpdate() {
	// Register providers for chains 1 and 2
	phm1 := NewProvidersHealthManager(1)
	phm2 := NewProvidersHealthManager(2)
	err := s.manager.RegisterProvidersHealthManager(s.ctx, phm1)
	s.Require().NoError(err)
	err = s.manager.RegisterProvidersHealthManager(s.ctx, phm2)
	s.Require().NoError(err)

	// Subscribe to kleem updates
	ch := s.manager.Subscribe()
	defer s.manager.Unsubscribe(ch)

	// Initially, both chains are up
	phm1.Update(s.ctx, []rpckleem.RpcProviderCallKleem{{Name: "provider1_chain1", Timestamp: time.Now(), Err: nil}})
	s.waitForUpdate(ch, rpckleem.KleemUp, 100*time.Millisecond)
	phm2.Update(s.ctx, []rpckleem.RpcProviderCallKleem{{Name: "provider1_chain2", Timestamp: time.Now(), Err: nil}})
	s.waitForUpdate(ch, rpckleem.KleemUp, 100*time.Millisecond)

	// Chain 2 goes down
	phm2.Update(s.ctx, []rpckleem.RpcProviderCallKleem{{Name: "provider1_chain2", Timestamp: time.Now(), Err: errors.New("connection error")}})
	s.waitForUpdate(ch, rpckleem.KleemUp, 100*time.Millisecond)

	// Chain 1 goes down after a delay
	phm1.Update(s.ctx, []rpckleem.RpcProviderCallKleem{{Name: "provider1_chain1", Timestamp: time.Now(), Err: errors.New("connection error")}})
	s.waitForUpdate(ch, rpckleem.KleemDown, 100*time.Millisecond)

	// Check that short kleem reflects the final state where both chains are down
	shortKleem := s.manager.GetKleemPerChain()
	s.Equal(rpckleem.KleemDown, shortKleem.Kleem.Kleem)
	s.Equal(rpckleem.KleemDown, shortKleem.KleemPerChain[1].Kleem) // Chain 1 is down
	s.Equal(rpckleem.KleemDown, shortKleem.KleemPerChain[2].Kleem) // Chain 2 is down
}

func TestBlockchainHealthManagerSuite(t *testing.T) {
	suite.Run(t, new(BlockchainHealthManagerSuite))
}
