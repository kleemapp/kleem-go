package healthmanager

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/kleemapp/kleem-go/internal/healthmanager/aggregator"
	"github.com/kleemapp/kleem-go/internal/healthmanager/rpckleem"
)

type ProvidersHealthManagerSuite struct {
	suite.Suite
	phm *ProvidersHealthManager
}

// SetupTest initializes the ProvidersHealthManager before each test
func (s *ProvidersHealthManagerSuite) SetupTest() {
	s.phm = NewProvidersHealthManager(1)
}

// Helper method to update providers and wait for a notification on the given channel
func (s *ProvidersHealthManagerSuite) updateAndWait(ch <-chan struct{}, kleemes []rpckleem.RpcProviderCallKleem, expectedChainKleem rpckleem.KleemType, timeout time.Duration) {
	s.phm.Update(context.Background(), kleemes)

	select {
	case <-ch:
		// Received notification
	case <-time.After(timeout):
		s.Fail("Timeout waiting for chain kleem update")
	}

	s.assertChainKleem(expectedChainKleem)
}

// Helper method to update providers and wait for a notification on the given channel
func (s *ProvidersHealthManagerSuite) updateAndExpectNoNotification(ch <-chan struct{}, kleemes []rpckleem.RpcProviderCallKleem, expectedChainKleem rpckleem.KleemType, timeout time.Duration) {
	s.phm.Update(context.Background(), kleemes)

	select {
	case <-ch:
		s.Fail("Unexpected kleem update")
	case <-time.After(timeout):
		// No notification as expected
	}

	s.assertChainKleem(expectedChainKleem)
}

// Helper method to assert the current chain kleem
func (s *ProvidersHealthManagerSuite) assertChainKleem(expected rpckleem.KleemType) {
	actual := s.phm.Kleem().Kleem
	s.Equal(expected, actual, fmt.Sprintf("Expected chain kleem to be %s", expected))
}

func (s *ProvidersHealthManagerSuite) TestInitialKleem() {
	s.assertChainKleem(rpckleem.KleemDown)
}

func (s *ProvidersHealthManagerSuite) TestUpdateProviderKleemes() {
	ch := s.phm.Subscribe()
	defer s.phm.Unsubscribe(ch)

	now := time.Now()
	duration1 := 100 * time.Millisecond
	duration2 := 200 * time.Millisecond

	s.updateAndWait(ch, []rpckleem.RpcProviderCallKleem{
		{
			Name:      "Provider1",
			Timestamp: now,
			Err:       nil,
			StartTime: now.Add(-duration1),
		},
		{
			Name:      "Provider2",
			Timestamp: now,
			Err:       context.DeadlineExceeded,
			StartTime: now.Add(-duration2),
		},
	}, rpckleem.KleemUp, time.Second)

	kleemMap := s.phm.GetKleemes()
	s.Len(kleemMap, 2, "Expected 2 provider kleemes")
	s.Equal(rpckleem.KleemUp, kleemMap["Provider1"].Kleem, "Expected Provider1 kleem to be Up")
	s.Equal(rpckleem.KleemDown, kleemMap["Provider2"].Kleem, "Expected Provider2 kleem to be Down")

	// Verify metrics for Provider1
	s.Equal(duration1, kleemMap["Provider1"].TotalDuration, "Expected Provider1 TotalDuration to match")
	s.Equal(int64(1), kleemMap["Provider1"].TotalRequests, "Expected Provider1 TotalRequests to be 1")
	s.Equal(int64(0), kleemMap["Provider1"].TotalTimeoutCount, "Expected Provider1 TotalTimeoutCount to be 0")

	// Verify metrics for Provider2
	s.Equal(duration2, kleemMap["Provider2"].TotalDuration, "Expected Provider2 TotalDuration to match")
	s.Equal(int64(1), kleemMap["Provider2"].TotalRequests, "Expected Provider2 TotalRequests to be 1")
	s.Equal(int64(1), kleemMap["Provider2"].TotalTimeoutCount, "Expected Provider2 TotalTimeoutCount to be 1")

	// Update with additional metrics
	laterTime := now.Add(1 * time.Minute)
	duration3 := 150 * time.Millisecond

	s.updateAndExpectNoNotification(ch, []rpckleem.RpcProviderCallKleem{
		{
			Name:      "Provider1",
			Timestamp: laterTime,
			Err:       nil,
			StartTime: laterTime.Add(-duration3),
		},
	}, rpckleem.KleemUp, 100*time.Millisecond)

	// Verify accumulated metrics for Provider1
	kleemMap = s.phm.GetKleemes()
	s.Equal(duration1+duration3, kleemMap["Provider1"].TotalDuration, "Expected Provider1 TotalDuration to accumulate")
	s.Equal(int64(2), kleemMap["Provider1"].TotalRequests, "Expected Provider1 TotalRequests to be 2")
	s.Equal(int64(0), kleemMap["Provider1"].TotalTimeoutCount, "Expected Provider1 TotalTimeoutCount to remain 0")
}

func (s *ProvidersHealthManagerSuite) TestChainKleemUpdatesOnce() {
	ch := s.phm.Subscribe()
	defer s.phm.Unsubscribe(ch)
	s.assertChainKleem(rpckleem.KleemDown)

	// Update providers to Down
	kleemes := []rpckleem.RpcProviderCallKleem{
		{Name: "Provider1", Timestamp: time.Now(), Err: errors.New("error")},
		{Name: "Provider2", Timestamp: time.Now(), Err: nil},
	}
	s.updateAndWait(ch, kleemes, rpckleem.KleemUp, time.Second)
	s.updateAndExpectNoNotification(ch, kleemes, rpckleem.KleemUp, 10*time.Millisecond)
}

func (s *ProvidersHealthManagerSuite) TestSubscribeReceivesOnlyOnChange() {
	ch := s.phm.Subscribe()
	defer s.phm.Unsubscribe(ch)

	// Update provider to Up and wait for notification
	upKleemes := []rpckleem.RpcProviderCallKleem{
		{Name: "Provider1", Timestamp: time.Now(), Err: nil},
	}
	s.updateAndWait(ch, upKleemes, rpckleem.KleemUp, time.Second)

	// Update provider to Down and wait for notification
	downKleemes := []rpckleem.RpcProviderCallKleem{
		{Name: "Provider1", Timestamp: time.Now(), Err: errors.New("some critical error")},
	}
	s.updateAndWait(ch, downKleemes, rpckleem.KleemDown, time.Second)

	s.updateAndExpectNoNotification(ch, downKleemes, rpckleem.KleemDown, 10*time.Millisecond)
}

func (s *ProvidersHealthManagerSuite) TestConcurrency() {
	var wg sync.WaitGroup
	providerCount := 1000

	s.phm.Update(context.Background(), []rpckleem.RpcProviderCallKleem{
		{Name: "ProviderUp", Timestamp: time.Now(), Err: nil},
	})

	ctx := context.Background()
	for i := 0; i < providerCount-1; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			providerName := fmt.Sprintf("Provider%d", i)
			var err error
			if i%2 == 0 {
				err = errors.New("error")
			}
			s.phm.Update(ctx, []rpckleem.RpcProviderCallKleem{
				{Name: providerName, Timestamp: time.Now(), Err: err},
			})
		}(i)
	}
	wg.Wait()

	kleemes := s.phm.GetKleemes()
	s.Len(kleemes, providerCount, "Expected 1000 provider kleemes")

	chainKleem := s.phm.Kleem().Kleem
	s.Equal(chainKleem, rpckleem.KleemUp, "Expected chain kleem to be either Up or Down")
}

// TestPanicWithNilAggregator tests that Update handles nil aggregator without panicking
// (refs https://github.com/kleemapp/kleem-go/issues/6462)
func (s *ProvidersHealthManagerSuite) TestPanicWithNilAggregator() {
	// Create ProvidersHealthManager with nil aggregator for testing
	phm := &ProvidersHealthManager{
		chainID:             1,
		aggregator:          nil, // Explicitly set to nil
		subscriptionManager: NewSubscriptionManager(),
	}

	// Test data
	callKleemes := []rpckleem.RpcProviderCallKleem{
		{Name: "Provider1", Timestamp: time.Now(), Err: nil},
	}

	// Call should not panic due to our nil check
	s.NotPanics(func() {
		phm.Update(context.Background(), callKleemes)
	}, "Update should not panic with nil aggregator thanks to nil check")
}

// TestPanicWithNilSubscriptionManager tests that emitChainKleem handles nil subscriptionManager without panicking
// (refs https://github.com/kleemapp/kleem-go/issues/6462)
func (s *ProvidersHealthManagerSuite) TestPanicWithNilSubscriptionManager() {
	// Create ProvidersHealthManager with nil subscriptionManager for testing
	phm := &ProvidersHealthManager{
		chainID:             1,
		aggregator:          aggregator.NewAggregator("1"),
		subscriptionManager: nil, // Explicitly set to nil
	}

	// Call should not panic due to our nil check
	s.NotPanics(func() {
		phm.emitChainKleem(context.Background())
	}, "emitChainKleem should not panic with nil subscriptionManager thanks to nil check")
}

// TestReset verifies that Reset sets lastKleem to nil and creates a new aggregator
func (s *ProvidersHealthManagerSuite) TestReset() {
	// First, update the providers to establish a known state
	ch := s.phm.Subscribe()
	defer s.phm.Unsubscribe(ch)

	// Update provider to Up and wait for notification
	upKleemes := []rpckleem.RpcProviderCallKleem{
		{Name: "Provider1", Timestamp: time.Now(), Err: nil},
	}
	s.updateAndWait(ch, upKleemes, rpckleem.KleemUp, time.Second)

	// Verify providers are in kleemes
	kleemesBeforeReset := s.phm.GetKleemes()
	s.Len(kleemesBeforeReset, 1, "Expected 1 provider kleem before reset")
	s.Contains(kleemesBeforeReset, "Provider1", "Expected Provider1 in kleemes before reset")

	// Capture the aggregator and lastKleem references before reset
	originalAggregator := s.phm.aggregator

	// Access the lastKleem field directly
	s.NotNil(s.phm.lastKleem, "lastKleem should not be nil before reset")

	// Reset the providers health manager
	s.phm.Reset()

	// Verify lastKleem is nil
	s.Nil(s.phm.lastKleem, "lastKleem should be nil after reset")

	// Verify aggregator was recreated (different instance)
	s.NotSame(originalAggregator, s.phm.aggregator, "Aggregator should be a new instance after reset")

	// Verify kleemes are cleared
	kleemesAfterReset := s.phm.GetKleemes()
	s.Empty(kleemesAfterReset, "Expected no provider kleemes after reset")

	// Verify chain ID remains the same
	s.Equal(uint64(1), s.phm.ChainID(), "Chain ID should remain unchanged after reset")
}

func TestProvidersHealthManagerSuite(t *testing.T) {
	suite.Run(t, new(ProvidersHealthManagerSuite))
}
