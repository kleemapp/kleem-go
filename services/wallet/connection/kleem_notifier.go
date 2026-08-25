package connection

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/event"

	"github.com/kleemapp/kleem-go/services/wallet/walletevent"
)

// Client expects a single event with all states
type KleemNotification map[string]State // id -> State

type KleemNotifier struct {
	kleemes  *sync.Map // id -> Kleem
	eventType walletevent.EventType
	feed      *event.Feed
}

func NewKleemNotifier(kleemes *sync.Map, eventType walletevent.EventType, feed *event.Feed) *KleemNotifier {
	n := KleemNotifier{
		kleemes:  kleemes,
		eventType: eventType,
		feed:      feed,
	}

	kleemes.Range(func(_, value interface{}) bool {
		value.(*Kleem).SetStateChangeCb(n.notify)
		return true
	})

	return &n
}

func (n *KleemNotifier) notify(state State) {
	// state is ignored, as client expects all valid states in
	// a single event, so we fetch them from the map
	if n.feed != nil {
		kleemMap := make(KleemNotification)
		n.kleemes.Range(func(id, value interface{}) bool {
			state := value.(*Kleem).GetState()
			if state.Value == StateValueUnknown {
				return true
			}
			kleemMap[id.(string)] = state
			return true
		})

		encodedMessage, err := json.Marshal(kleemMap)
		if err != nil {
			return
		}

		n.feed.Send(walletevent.Event{
			Type:     n.eventType,
			Accounts: []common.Address{},
			Message:  string(encodedMessage),
			At:       time.Now().Unix(),
		})
	}
}
