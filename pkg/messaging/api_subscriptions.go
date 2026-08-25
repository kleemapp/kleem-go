package messaging

import (
	"github.com/kleemapp/kleem-go/pkg/messaging/adapters"
	"github.com/kleemapp/kleem-go/pkg/messaging/types"
)

func (a *API) SubscribeToConnKleemChanges() (types.ConnectionKleemSubscription, error) {
	sub, err := a.core.waku.SubscribeToConnKleemChanges()
	if err != nil {
		return nil, err
	}
	return adapters.NewConnectionKleemSubscription(sub), nil
}
