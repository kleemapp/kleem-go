package messaging

import (
	mvdsnode "github.com/kleem-im/mvds/node"

	"github.com/kleemapp/kleem-go/pkg/messaging/common"
	"github.com/kleemapp/kleem-go/pkg/messaging/layers/encryption"
	"github.com/kleemapp/kleem-go/pkg/messaging/layers/segmentation"
	"github.com/kleemapp/kleem-go/pkg/messaging/layers/transport"
)

type Persistence interface {
	TransportStorage() transport.Persistence
	SegmentationStorage() segmentation.Persistence
	MVDSStorage() mvdsnode.Persistence
	EncryptionStorage() encryption.Persistence

	MessageConfirmationStorage() common.MessageConfirmationPersistence
	HashRatchetStorage() common.HashRatchetPersistence
}
