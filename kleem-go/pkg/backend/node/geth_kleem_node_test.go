package node

import (
	"os"
	"path"
	"testing"

	"go.uber.org/zap"

	"github.com/stretchr/testify/require"

	"github.com/kleemapp/kleem-go/internal/rpc/network/testutil"
	"github.com/kleemapp/kleem-go/internal/testutils"
	"github.com/kleemapp/kleem-go/params"
	walletcommon "github.com/kleemapp/kleem-go/services/wallet/common"
)

func TestKleemNodeStart(t *testing.T) {
	config, err := params.NewNodeConfig("", walletcommon.KleemNetworkSepolia)
	require.NoError(t, err)

	// KleemNode startup always creates & starts TokenManager, which requires at least one active network.
	config.Networks = testutil.MinimalActiveNetworks()

	n := New(nil, nil, testutils.MustCreateTestLogger())

	// checks before node is started
	require.Nil(t, n.Config())
	require.Nil(t, n.RPCClient())

	appDB, walletDB, stop, err := setupTestDBs()
	defer func() {
		err := stop()
		if err != nil {
			n.logger.Error("stopping db", zap.Error(err))
		}
	}()
	require.NoError(t, err)
	n.appDB = appDB
	n.walletDB = walletDB

	// start node
	require.NoError(t, n.Start(config))

	// checks after node is started
	require.True(t, n.IsRunning())
	require.NotNil(t, n.Config())
	require.NotNil(t, n.RPCClient())

	// try to start already started node
	require.EqualError(t, n.Start(config), ErrNodeRunning.Error())

	// stop node
	require.NoError(t, n.Stop())
	// try to stop already stopped node
	require.EqualError(t, n.Stop(), ErrNoRunningNode.Error())

	// checks after node is stopped
	require.Nil(t, n.RPCClient())
}

func TestKleemNodeWithDataDir(t *testing.T) {
	dir := t.TempDir()

	// keystore directory
	keyStoreDir := path.Join(dir, "keystore")
	err := os.MkdirAll(keyStoreDir, os.ModePerm)
	require.NoError(t, err)

	// Start requires at least one active network because TokenManager is started during node startup.
	config := params.NodeConfig{
		RootDataDir: dir,
		Networks:    testutil.MinimalActiveNetworks(),
	}

	n, stop1, stop2, err := createKleemNode()
	defer func() {
		err := stop1()
		if err != nil {
			n.logger.Error("stopping db", zap.Error(err))
		}
	}()
	defer func() {
		err := stop2()
		if err != nil {
			n.logger.Error("stopping multiaccount db", zap.Error(err))
		}
	}()
	require.NoError(t, err)

	require.NoError(t, n.Start(&config))
	require.NoError(t, n.Stop())
}
