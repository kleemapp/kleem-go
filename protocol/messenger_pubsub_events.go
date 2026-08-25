package protocol

import (
	"github.com/kleemapp/kleem-go/pkg/messaging/types"
	"github.com/kleemapp/kleem-go/protocol/common"
)

type RetrievedMessagesEvent struct {
	Filter     types.ChatFilter
	SHHMessage *types.ReceivedMessage
	Messages   []*common.KleemMessage
}
