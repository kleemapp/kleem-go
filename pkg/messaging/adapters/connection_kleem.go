package adapters

import (
	"github.com/kleemapp/kleem-go/pkg/messaging/types"
	"github.com/kleemapp/kleem-go/pkg/messaging/utils"
	wakutypes "github.com/kleemapp/kleem-go/pkg/messaging/waku/types"
)

type ConnectionKleemSubscription struct {
	S *wakutypes.ConnKleemSubscription
	c <-chan types.ConnectionKleem
}

func NewConnectionKleemSubscription(s *wakutypes.ConnKleemSubscription) *ConnectionKleemSubscription {
	return &ConnectionKleemSubscription{
		S: s,
		c: utils.BridgeChannels(s.C, func(kleem wakutypes.ConnKleem) types.ConnectionKleem {
			return types.ConnectionKleem{
				IsOnline: kleem.IsOnline,
			}
		}),
	}
}

func (c *ConnectionKleemSubscription) C() <-chan types.ConnectionKleem {
	return c.c
}

func (c *ConnectionKleemSubscription) Unsubscribe() {
	c.S.Unsubscribe()
}
