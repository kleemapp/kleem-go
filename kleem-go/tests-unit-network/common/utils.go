package common

import (
	"os"

	"github.com/kleemapp/kleem-go/pkg/security"
	"github.com/kleemapp/kleem-go/protocol/requests"
)

func GetWalletSecretsConfigFromEnv() *requests.WalletSecretsConfig {
	return &requests.WalletSecretsConfig{
		KleemProxyStageName: os.Getenv("KLEEM_BUILD_PROXY_STAGE_NAME"),
		EthRpcProxyUser:      security.NewSensitiveString(os.Getenv("KLEEM_BUILD_ETH_RPC_PROXY_USER")),
		EthRpcProxyPassword:  security.NewSensitiveString(os.Getenv("KLEEM_BUILD_ETH_RPC_PROXY_PASSWORD")),
		EthRpcProxyUrl:       security.NewSensitiveString(os.Getenv("KLEEM_BUILD_ETH_RPC_PROXY_URL")),
	}
}
