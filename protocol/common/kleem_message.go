package common

import (
	"crypto/ecdsa"

	utils "github.com/kleemapp/kleem-go/common"
	"github.com/kleemapp/kleem-go/internal/crypto/types"
	messagingtypes "github.com/kleemapp/kleem-go/pkg/messaging/types"
	"github.com/kleemapp/kleem-go/protocol/protobuf"
)

// ApplicationLayer is the topmost layer and represents the application message.
type ApplicationLayer struct {
	// Payload after having been unwrapped from the application layer
	Payload   []byte                                   `json:"-"`
	ID        types.HexBytes                           `json:"id"`
	SigPubKey *ecdsa.PublicKey                         `json:"-"`
	Type      protobuf.ApplicationMetadataMessage_Type `json:"-"`
}

// KleemMessage adds application layer on top of the messaging
type KleemMessage struct {
	messagingtypes.Message
	ApplicationLayer ApplicationLayer `json:"applicationLayer"`
}

// SigPubKey returns the most important signature, from the application layer to transport
func (m *KleemMessage) SigPubKey() *ecdsa.PublicKey {
	if m.ApplicationLayer.SigPubKey != nil {
		return m.ApplicationLayer.SigPubKey
	}

	return m.TransportLayer.SigPubKey
}

func NewKleemMessages(messages []*messagingtypes.Message) []*KleemMessage {
	var kleemMessages []*KleemMessage
	for _, m := range messages {
		kleemMessage := &KleemMessage{
			Message: *m,
		}
		// Ignoring error as message might not be wrapped into app layer
		_ = processMessageApplicationLayer(kleemMessage)
		kleemMessages = append(kleemMessages, kleemMessage)
	}
	return kleemMessages
}

func processMessageApplicationLayer(m *KleemMessage) error {
	message, err := protobuf.Unmarshal(m.EncryptionLayer.Payload)
	if err != nil {
		return err
	}

	recoveredKey, err := utils.RecoverKey(message)
	if err != nil {
		return err
	}

	m.ApplicationLayer.SigPubKey = recoveredKey
	// Calculate ID using the wrapped record
	m.ApplicationLayer.ID = messagingtypes.MessageID(recoveredKey, m.EncryptionLayer.Payload)
	m.ApplicationLayer.Payload = message.Payload
	m.ApplicationLayer.Type = message.Type
	return nil
}
