package common

import (
	"crypto/ecdsa"

	messagingevents "github.com/kleemapp/kleem-go/pkg/messaging/events"
)

type MessageEvent struct {
	ScheduledMessage *ScheduledMessageEvent
	SentMessage      *messagingevents.SentMessage
}

type ScheduledMessageEvent struct {
	Recipient  *ecdsa.PublicKey
	RawMessage *RawMessage
}
