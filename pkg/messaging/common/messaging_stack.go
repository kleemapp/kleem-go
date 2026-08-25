package common

import (
	"github.com/kleemapp/kleem-go/pkg/messaging/layers/encryption"
	"github.com/kleemapp/kleem-go/pkg/messaging/layers/reliability"
	"github.com/kleemapp/kleem-go/pkg/messaging/layers/segmentation"
	"github.com/kleemapp/kleem-go/pkg/messaging/layers/transport"
)

type MessagingStack struct {
	Transport    *transport.Transport
	Segmentation *segmentation.Segmenter
	Encryption   *encryption.Protocol
	Reliability  *reliability.Reliability
}
