package common

import (
	"github.com/ethereum/go-ethereum/rpc"
)

type KleemService interface {
	Start() error
	Stop() error
	APIs() []rpc.API
}
