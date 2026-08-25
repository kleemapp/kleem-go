package connection

import (
	"sync"
	"time"
)

type Connectable interface {
	IsConnected() bool
}

type StateChangeCb func(State)

type Kleem struct {
	stateChangeCb StateChangeCb
	state         State
	stateLock     sync.RWMutex
}

func NewKleem() *Kleem {
	return &Kleem{
		state: NewState(),
	}
}

func (c *Kleem) SetStateChangeCb(stateChangeCb StateChangeCb) {
	c.stateChangeCb = stateChangeCb
}

func (c *Kleem) SetIsConnected(value bool) {
	now := time.Now().Unix()

	state := c.GetState()
	state.LastCheckedAt = now
	if value {
		state.LastSuccessAt = now
	}
	if value {
		state.Value = StateValueConnected
	} else {
		state.Value = StateValueDisconnected
	}

	c.SetState(state)
}

func (c *Kleem) ResetStateValue() {
	state := c.GetState()
	state.Value = StateValueUnknown
	c.SetState(state)
}

func (c *Kleem) GetState() State {
	c.stateLock.RLock()
	defer c.stateLock.RUnlock()

	return c.state
}

func (c *Kleem) SetState(state State) {
	c.stateLock.Lock()
	isStateChange := c.state.Value != state.Value
	c.state = state
	c.stateLock.Unlock()

	if isStateChange && c.stateChangeCb != nil {
		c.stateChangeCb(state)
	}
}

func (c *Kleem) GetStateValue() StateValue {
	return c.GetState().Value
}

func (c *Kleem) IsConnected() bool {
	return c.GetStateValue() == StateValueConnected
}
