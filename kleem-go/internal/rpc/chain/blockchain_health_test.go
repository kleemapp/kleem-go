package chain

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	sdkethclient "github.com/kleem-im/go-wallet-sdk/pkg/ethclient"

	healthmanager "github.com/kleemapp/kleem-go/internal/healthmanager"
	"github.com/kleemapp/kleem-go/internal/healthmanager/rpckleem"
	ethclient "github.com/kleemapp/kleem-go/internal/rpc/chain/ethclient"
	mockEthclient "github.com/kleemapp/kleem-go/internal/rpc/chain/ethclient/mock/client/ethclient"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/ethereum/go-ethereum/common"

	"go.uber.org/mock/gomock"
)

type BlockchainHealthSuite struct {
	suite.Suite
	blockchainHealthManager *healthmanager.BlockchainHealthManager
	mockProviders           map[uint64]*healthmanager.ProvidersHealthManager
	mockEthClients          map[uint64]*mockEthclient.MockRPSLimitedEthClientInterface
	clients                 map[uint64]*ClientWithFallback
	mockCtrl                *gomock.Controller
}

func (s *BlockchainHealthSuite) SetupTest() {
	s.blockchainHealthManager = healthmanager.NewBlockchainHealthManager()
	s.mockProviders = make(map[uint64]*healthmanager.ProvidersHealthManager)
	s.mockEthClients = make(map[uint64]*mockEthclient.MockRPSLimitedEthClientInterface)
	s.clients = make(map[uint64]*ClientWithFallback)
	s.mockCtrl = gomock.NewController(s.T())
}

func (s *BlockchainHealthSuite) TearDownTest() {
	s.blockchainHealthManager.Stop()
	s.mockCtrl.Finish()
}

func (s *BlockchainHealthSuite) setupClients(chainIDs []uint64) {
	ctx := context.Background()

	for _, chainID := range chainIDs {
		mockEthClient := mockEthclient.NewMockRPSLimitedEthClientInterface(s.mockCtrl)
		mockEthClient.EXPECT().GetProviderName().AnyTimes().Return(fmt.Sprintf("test_client_chain_%d_provider", chainID))
		mockEthClient.EXPECT().GetCircuitName().AnyTimes().Return(fmt.Sprintf("test_client_chain_%d_circuit", chainID))
		mockEthClient.EXPECT().GetLimiter().AnyTimes().Return(nil)
		mockEthClient.EXPECT().ExecuteWithRPSLimit(gomock.Any()).DoAndReturn(func(f func(client ethclient.EthClientInterface) (interface{}, error)) (interface{}, error) {
			return f(mockEthClient)
		}).AnyTimes()

		phm := healthmanager.NewProvidersHealthManager(chainID)
		client := NewClient([]ethclient.RPSLimitedEthClientInterface{mockEthClient}, chainID, phm)

		err := s.blockchainHealthManager.RegisterProvidersHealthManager(ctx, phm)
		require.NoError(s.T(), err)

		s.mockProviders[chainID] = phm
		s.mockEthClients[chainID] = mockEthClient
		s.clients[chainID] = client
	}
}

func (s *BlockchainHealthSuite) simulateChainKleem(chainID uint64, up bool) {
	client, exists := s.clients[chainID]
	require.True(s.T(), exists, "Client for chainID %d not found", chainID)

	mockEthClient := s.mockEthClients[chainID]
	ctx := context.Background()
	hash := common.HexToHash("0x1234")

	if up {
		block := &sdkethclient.BlockWithTxHashes{}
		mockEthClient.EXPECT().EthGetBlockByHashWithTxHashes(ctx, hash).Return(block, nil).Times(1)
		_, err := client.EthGetBlockByHashWithTxHashes(ctx, hash)
		require.NoError(s.T(), err)
	} else {
		mockEthClient.EXPECT().EthGetBlockByHashWithTxHashes(ctx, hash).Return(nil, errors.New("no such host")).Times(1)
		_, err := client.EthGetBlockByHashWithTxHashes(ctx, hash)
		require.Error(s.T(), err)
	}
}

func (s *BlockchainHealthSuite) waitForKleem(kleemCh chan struct{}, expectedKleem rpckleem.KleemType) {
	timeout := time.After(2 * time.Second)
	for {
		select {
		case <-kleemCh:
			kleem := s.blockchainHealthManager.Kleem()
			if kleem.Kleem == expectedKleem {
				return
			}
		case <-timeout:
			s.T().Errorf("Did not receive expected blockchain kleem update in time")
			return
		}
	}
}

func (s *BlockchainHealthSuite) TestAllChainsUp() {
	s.setupClients([]uint64{1, 2, 3})

	kleemCh := s.blockchainHealthManager.Subscribe()
	defer s.blockchainHealthManager.Unsubscribe(kleemCh)

	s.simulateChainKleem(1, true)
	s.simulateChainKleem(2, true)
	s.simulateChainKleem(3, true)

	s.waitForKleem(kleemCh, rpckleem.KleemUp)
}

func (s *BlockchainHealthSuite) TestSomeChainsDown() {
	s.setupClients([]uint64{1, 2, 3})

	kleemCh := s.blockchainHealthManager.Subscribe()
	defer s.blockchainHealthManager.Unsubscribe(kleemCh)

	s.simulateChainKleem(1, true)
	s.simulateChainKleem(2, false)
	s.simulateChainKleem(3, true)

	s.waitForKleem(kleemCh, rpckleem.KleemUp)
}

func (s *BlockchainHealthSuite) TestAllChainsDown() {
	s.setupClients([]uint64{1, 2})

	kleemCh := s.blockchainHealthManager.Subscribe()
	defer s.blockchainHealthManager.Unsubscribe(kleemCh)

	s.simulateChainKleem(1, false)
	s.simulateChainKleem(2, false)

	s.waitForKleem(kleemCh, rpckleem.KleemDown)
}

func (s *BlockchainHealthSuite) TestChainKleemChanges() {
	s.setupClients([]uint64{1, 2})

	kleemCh := s.blockchainHealthManager.Subscribe()
	defer s.blockchainHealthManager.Unsubscribe(kleemCh)

	s.simulateChainKleem(1, false)
	s.simulateChainKleem(2, false)
	s.waitForKleem(kleemCh, rpckleem.KleemDown)

	s.simulateChainKleem(1, true)
	s.waitForKleem(kleemCh, rpckleem.KleemUp)
}

func (s *BlockchainHealthSuite) TestGetFullKleem() {
	// Setup clients for chain IDs 1 and 2
	s.setupClients([]uint64{1, 2})

	// Subscribe to blockchain kleem updates
	kleemCh := s.blockchainHealthManager.Subscribe()
	defer s.blockchainHealthManager.Unsubscribe(kleemCh)

	now := time.Now()
	duration1 := 100 * time.Millisecond
	duration2 := 200 * time.Millisecond
	duration3 := 150 * time.Millisecond
	duration4 := 250 * time.Millisecond

	// Simulate provider kleemes for chain 1 with metrics
	providerCallKleemesChain1 := []rpckleem.RpcProviderCallKleem{
		{
			Name:      "provider1_chain1",
			Timestamp: now,
			Err:       nil, // Up
			StartTime: now.Add(-duration1),
		},
		{
			Name:      "provider2_chain1",
			Timestamp: now,
			Err:       context.DeadlineExceeded, // Down
			StartTime: now.Add(-duration2),
		},
	}
	ctx := context.Background()
	s.mockProviders[1].Update(ctx, providerCallKleemesChain1)

	// Simulate provider kleemes for chain 2 with metrics
	providerCallKleemesChain2 := []rpckleem.RpcProviderCallKleem{
		{
			Name:      "provider1_chain2",
			Timestamp: now,
			Err:       nil, // Up
			StartTime: now.Add(-duration3),
		},
		{
			Name:      "provider2_chain2",
			Timestamp: now,
			Err:       context.DeadlineExceeded, // Down
			StartTime: now.Add(-duration4),
		},
	}
	s.mockProviders[2].Update(ctx, providerCallKleemesChain2)

	// Wait for kleem event to be triggered before getting full kleem
	s.waitForKleem(kleemCh, rpckleem.KleemUp)

	// Get the full kleem from the BlockchainHealthManager
	fullKleem := s.blockchainHealthManager.GetFullKleem()

	// Assert overall blockchain kleem
	require.Equal(s.T(), rpckleem.KleemUp, fullKleem.Kleem.Kleem)

	// Assert provider kleemes per chain
	require.Contains(s.T(), fullKleem.KleemPerChainPerProvider, uint64(1))
	require.Contains(s.T(), fullKleem.KleemPerChainPerProvider, uint64(2))

	// Provider kleemes for chain 1
	providerKleemesChain1 := fullKleem.KleemPerChainPerProvider[1]
	require.Contains(s.T(), providerKleemesChain1, "provider1_chain1")
	require.Contains(s.T(), providerKleemesChain1, "provider2_chain1")

	provider1Chain1Kleem := providerKleemesChain1["provider1_chain1"]
	require.Equal(s.T(), rpckleem.KleemUp, provider1Chain1Kleem.Kleem)
	require.Equal(s.T(), duration1, provider1Chain1Kleem.TotalDuration)
	require.Equal(s.T(), int64(1), provider1Chain1Kleem.TotalRequests)
	require.Equal(s.T(), int64(0), provider1Chain1Kleem.TotalTimeoutCount)

	provider2Chain1Kleem := providerKleemesChain1["provider2_chain1"]
	require.Equal(s.T(), rpckleem.KleemDown, provider2Chain1Kleem.Kleem)
	require.Equal(s.T(), duration2, provider2Chain1Kleem.TotalDuration)
	require.Equal(s.T(), int64(1), provider2Chain1Kleem.TotalRequests)
	require.Equal(s.T(), int64(1), provider2Chain1Kleem.TotalTimeoutCount)

	// Provider kleemes for chain 2
	providerKleemesChain2 := fullKleem.KleemPerChainPerProvider[2]
	require.Contains(s.T(), providerKleemesChain2, "provider1_chain2")
	require.Contains(s.T(), providerKleemesChain2, "provider2_chain2")

	provider1Chain2Kleem := providerKleemesChain2["provider1_chain2"]
	require.Equal(s.T(), rpckleem.KleemUp, provider1Chain2Kleem.Kleem)
	require.Equal(s.T(), duration3, provider1Chain2Kleem.TotalDuration)
	require.Equal(s.T(), int64(1), provider1Chain2Kleem.TotalRequests)
	require.Equal(s.T(), int64(0), provider1Chain2Kleem.TotalTimeoutCount)

	provider2Chain2Kleem := providerKleemesChain2["provider2_chain2"]
	require.Equal(s.T(), rpckleem.KleemDown, provider2Chain2Kleem.Kleem)
	require.Equal(s.T(), duration4, provider2Chain2Kleem.TotalDuration)
	require.Equal(s.T(), int64(1), provider2Chain2Kleem.TotalRequests)
	require.Equal(s.T(), int64(1), provider2Chain2Kleem.TotalTimeoutCount)

	// Verify aggregated kleem for chain 1
	chain1Kleem := fullKleem.KleemPerChain[1]
	require.Equal(s.T(), rpckleem.KleemUp, chain1Kleem.Kleem)
	require.Equal(s.T(), duration1+duration2, chain1Kleem.TotalDuration)
	require.Equal(s.T(), int64(2), chain1Kleem.TotalRequests)
	require.Equal(s.T(), int64(1), chain1Kleem.TotalTimeoutCount)

	// Verify aggregated kleem for chain 2
	chain2Kleem := fullKleem.KleemPerChain[2]
	require.Equal(s.T(), rpckleem.KleemUp, chain2Kleem.Kleem)
	require.Equal(s.T(), duration3+duration4, chain2Kleem.TotalDuration)
	require.Equal(s.T(), int64(2), chain2Kleem.TotalRequests)
	require.Equal(s.T(), int64(1), chain2Kleem.TotalTimeoutCount)

	// Verify overall aggregated kleem
	overallKleem := fullKleem.Kleem
	require.Equal(s.T(), rpckleem.KleemUp, overallKleem.Kleem)
	require.Equal(s.T(), duration1+duration2+duration3+duration4, overallKleem.TotalDuration)
	require.Equal(s.T(), int64(4), overallKleem.TotalRequests)
	require.Equal(s.T(), int64(2), overallKleem.TotalTimeoutCount)

	// Serialization to JSON works without errors
	jsonData, err := json.MarshalIndent(fullKleem, "", "  ")
	require.NoError(s.T(), err)
	require.NotEmpty(s.T(), jsonData)
}

func (s *BlockchainHealthSuite) TestGetShortKleem() {
	// Setup clients for chain IDs 1 and 2
	s.setupClients([]uint64{1, 2})

	// Subscribe to blockchain kleem updates
	kleemCh := s.blockchainHealthManager.Subscribe()
	defer s.blockchainHealthManager.Unsubscribe(kleemCh)

	now := time.Now()
	duration1 := 100 * time.Millisecond
	duration2 := 200 * time.Millisecond
	duration3 := 150 * time.Millisecond
	duration4 := 250 * time.Millisecond

	// Simulate provider kleemes for chain 1 with metrics
	providerCallKleemesChain1 := []rpckleem.RpcProviderCallKleem{
		{
			Name:      "provider1_chain1",
			Timestamp: now,
			Err:       nil, // Up
			StartTime: now.Add(-duration1),
		},
		{
			Name:      "provider2_chain1",
			Timestamp: now,
			Err:       context.DeadlineExceeded, // Down
			StartTime: now.Add(-duration2),
		},
	}
	ctx := context.Background()
	s.mockProviders[1].Update(ctx, providerCallKleemesChain1)

	// Simulate provider kleemes for chain 2 with metrics
	providerCallKleemesChain2 := []rpckleem.RpcProviderCallKleem{
		{
			Name:      "provider1_chain2",
			Timestamp: now,
			Err:       nil, // Up
			StartTime: now.Add(-duration3),
		},
		{
			Name:      "provider2_chain2",
			Timestamp: now,
			Err:       context.DeadlineExceeded, // Down
			StartTime: now.Add(-duration4),
		},
	}
	s.mockProviders[2].Update(ctx, providerCallKleemesChain2)

	// Wait for kleem event to be triggered before getting short kleem
	s.waitForKleem(kleemCh, rpckleem.KleemUp)

	// Get the short kleem from the BlockchainHealthManager
	shortKleem := s.blockchainHealthManager.GetKleemPerChain()

	// Assert overall blockchain kleem
	require.Equal(s.T(), rpckleem.KleemUp, shortKleem.Kleem.Kleem)

	// Assert chain kleemes
	require.Contains(s.T(), shortKleem.KleemPerChain, uint64(1))
	require.Contains(s.T(), shortKleem.KleemPerChain, uint64(2))

	// Verify metrics for chain 1
	chain1Kleem := shortKleem.KleemPerChain[1]
	require.Equal(s.T(), rpckleem.KleemUp, chain1Kleem.Kleem)
	require.Equal(s.T(), duration1+duration2, chain1Kleem.TotalDuration)
	require.Equal(s.T(), int64(2), chain1Kleem.TotalRequests)
	require.Equal(s.T(), int64(1), chain1Kleem.TotalTimeoutCount)

	// Verify metrics for chain 2
	chain2Kleem := shortKleem.KleemPerChain[2]
	require.Equal(s.T(), rpckleem.KleemUp, chain2Kleem.Kleem)
	require.Equal(s.T(), duration3+duration4, chain2Kleem.TotalDuration)
	require.Equal(s.T(), int64(2), chain2Kleem.TotalRequests)
	require.Equal(s.T(), int64(1), chain2Kleem.TotalTimeoutCount)

	// Verify overall aggregated kleem
	overallKleem := shortKleem.Kleem
	require.Equal(s.T(), rpckleem.KleemUp, overallKleem.Kleem)
	require.Greater(s.T(), overallKleem.TotalDuration, time.Duration(0), "Overall should have non-zero duration")
	require.Equal(s.T(), int64(4), overallKleem.TotalRequests)
	require.Equal(s.T(), int64(2), overallKleem.TotalTimeoutCount)

	// Serialization to JSON works without errors
	jsonData, err := json.MarshalIndent(shortKleem, "", "  ")
	require.NoError(s.T(), err)
	require.NotEmpty(s.T(), jsonData)
}

func TestBlockchainHealthSuite(t *testing.T) {
	suite.Run(t, new(BlockchainHealthSuite))
}
