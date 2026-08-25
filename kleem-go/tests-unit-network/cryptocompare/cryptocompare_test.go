package cryptocompare_tests

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"go.uber.org/mock/gomock"

	"github.com/kleemapp/kleem-go/internal/db/appdatabase"
	"github.com/kleemapp/kleem-go/internal/db/walletdatabase"
	mock_network "github.com/kleemapp/kleem-go/internal/rpc/network/mock"
	"github.com/kleemapp/kleem-go/internal/testutils"
	"github.com/kleemapp/kleem-go/params"
	"github.com/kleemapp/kleem-go/pkg/pubsub"
	protocolsqlite "github.com/kleemapp/kleem-go/protocol/sqlite"
	w_common "github.com/kleemapp/kleem-go/services/wallet/common"
	"github.com/kleemapp/kleem-go/services/wallet/thirdparty/market/cryptocompare"
	"github.com/kleemapp/kleem-go/services/wallet/token"
	tokentypes "github.com/kleemapp/kleem-go/services/wallet/token/types"
)

func getTokenSymbols(t *testing.T) []*tokentypes.Token {
	appDB, err := testutils.SetupTestMemorySQLDB(appdatabase.DbInitializer{})
	require.NoError(t, err)
	require.NoError(t, protocolsqlite.Migrate(appDB))

	walletDB, err := testutils.SetupTestMemorySQLDB(walletdatabase.DbInitializer{})
	require.NoError(t, err)

	networksList := []params.Network{
		{
			ChainID: w_common.EthereumMainnet,
		},
		{
			ChainID: w_common.OptimismMainnet,
		},
		{
			ChainID: w_common.ArbitrumMainnet,
		},
		{
			ChainID: w_common.BaseMainnet,
		},
		{
			ChainID: w_common.BSCMainnet,
		},
	}

	ptrNetworkList := make([]*params.Network, 0, len(networksList))
	for i := range networksList {
		ptrNetworkList = append(ptrNetworkList, &networksList[i])
	}

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()
	networkManager := mock_network.NewMockManagerInterface(ctrl)
	networkManager.EXPECT().Get(gomock.Any()).Return(ptrNetworkList, nil).AnyTimes()
	networkManager.EXPECT().GetAll().Return(ptrNetworkList, nil).AnyTimes()
	networkManager.EXPECT().GetEmbeddedNetworks().Return(networksList).AnyTimes()
	networkManager.EXPECT().GetActiveNetworks().Return(ptrNetworkList, nil).AnyTimes()
	networkManager.EXPECT().GetPublisher().Return(pubsub.NewPublisher()).AnyTimes()
	networkManager.EXPECT().GetTestNetworksEnabled().Return(false, nil).AnyTimes()

	// Skeleton token store to get full list of tokens
	tm, err := token.NewTokenManager(walletDB, nil, nil, networkManager, appDB, nil, nil, nil, nil, time.Hour, time.Hour)
	require.NoError(t, err)

	err = tm.Start(context.Background())
	require.NoError(t, err)

	tokens, err := tm.GetTokensOfInterestForActiveNetworksMode()
	require.NoError(t, err)
	require.Greater(t, len(tokens), 0)

	return tokens
}

func TestFetchPrices(t *testing.T) {
	tokens := getTokenSymbols(t)

	stdClient := cryptocompare.NewClient()
	_, err := stdClient.FetchPrices(tokens, []string{"USD"})
	require.NoError(t, err)
}

func TestFetchTokenMarketValues(t *testing.T) {
	tokens := getTokenSymbols(t)

	stdClient := cryptocompare.NewClient()
	_, err := stdClient.FetchTokenMarketValues(tokens, "USD")
	require.NoError(t, err)
}
