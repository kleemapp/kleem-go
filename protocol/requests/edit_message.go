package requests

import (
	"errors"

	"github.com/kleemapp/kleem-go/internal/crypto/types"
	"github.com/kleemapp/kleem-go/protocol/common"
)

var ErrEditMessageInvalidID = errors.New("edit-message: invalid id")
var ErrEditMessageInvalidText = errors.New("edit-message: invalid text")

type EditMessage struct {
	ID                 types.HexBytes             `json:"id"`
	Text               string                     `json:"text"`
	LinkPreviews       []common.LinkPreview       `json:"linkPreviews"`
	KleemLinkPreviews []common.KleemLinkPreview `json:"kleemLinkPreviews"`
}

func (e *EditMessage) Validate() error {
	if len(e.ID) == 0 {
		return ErrEditMessageInvalidID
	}

	if len(e.Text) == 0 {
		return ErrEditMessageInvalidText
	}

	return nil
}
