package alchemy

import (
	"fmt"
	"strings"

	"github.com/kleemapp/kleem-go/params/networkdefaults"
	walletCommon "github.com/kleemapp/kleem-go/services/wallet/common"
	"github.com/kleemapp/kleem-go/services/wallet/thirdparty"
)

const (
	NftProxyHostSuffix = "nft.kleem.im"
)

// GetNftProxyHost creates NFT proxy base URL based on stage name
func GetNftProxyHost(customURL, stageName string) string {
	if customURL != "" {
		return strings.TrimRight(customURL, "/")
	}
	if stageName == "" {
		stageName = "test"
	}
	return fmt.Sprintf("https://%s.%s", stageName, NftProxyHostSuffix)
}

// GetNftProxyBaseURL creates NFT proxy URL for a specific chain
func GetNftProxyBaseURL(customURL, stageName string, chainID walletCommon.ChainID) (string, error) {
	host := GetNftProxyHost(customURL, stageName)

	chainName, networkName := networkdefaults.GetProxyChainAndNetworkName(uint64(chainID))
	if networkName == "" || chainName == "" {
		return "", thirdparty.ErrChainIDNotSupported
	}

	return fmt.Sprintf("%s/%s/%s/nft/v3", host, chainName, networkName), nil
}
