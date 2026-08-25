package tokenbalances

import (
	wCommon "github.com/kleemapp/kleem-go/services/wallet/common"
	"github.com/kleemapp/kleem-go/services/wallet/multistandardbalance"
)

var NativeTokenAddress = wCommon.ZeroAddress()

type AccountAddress = multistandardbalance.AccountAddress
type ContractAddress = multistandardbalance.ContractAddress
