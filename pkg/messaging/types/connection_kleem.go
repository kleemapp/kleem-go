package types

type ConnectionKleem struct {
	IsOnline bool `json:"isOnline"`
}

type ConnectionKleemSubscription interface {
	C() <-chan ConnectionKleem
	Unsubscribe()
}
