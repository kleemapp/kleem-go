package adapters

import (
	"github.com/kleemapp/kleem-go/internal/db/multiaccounts/accounts"
	"github.com/kleemapp/kleem-go/internal/db/multiaccounts/settings"
	"github.com/kleemapp/kleem-go/protocol"
	"github.com/kleemapp/kleem-go/protocol/communities"
	"github.com/kleemapp/kleem-go/protocol/contacts"
)

type LinkPreviewSettingsAdapter struct {
	db *accounts.Database
}

func NewLinkPreviewSettingsAdapter(db *accounts.Database) *LinkPreviewSettingsAdapter {
	return &LinkPreviewSettingsAdapter{
		db: db,
	}
}

func (a *LinkPreviewSettingsAdapter) GetUnfurlingMode() (settings.URLUnfurlingModeType, error) {
	mode, err := a.db.URLUnfurlingMode()
	return settings.URLUnfurlingModeType(mode), err
}

type LinkPreviewMessengerAdapter struct {
	messenger *protocol.Messenger
}

func NewLinkPreviewMessengerAdapter(m *protocol.Messenger) *LinkPreviewMessengerAdapter {
	return &LinkPreviewMessengerAdapter{
		messenger: m,
	}
}

func (a *LinkPreviewMessengerAdapter) GetContactByID(pubKey string) (*contacts.Contact, error) {
	if a.messenger == nil {
		return nil, ErrMessengerNotReady
	}
	return a.messenger.GetContactByID(pubKey), nil
}

func (a *LinkPreviewMessengerAdapter) FetchContact(contactID string, waitForResponse bool) (*contacts.Contact, error) {
	if a.messenger == nil {
		return nil, ErrMessengerNotReady
	}
	return a.messenger.FetchContact(contactID, waitForResponse)
}

func (a *LinkPreviewMessengerAdapter) FetchCommunity(communityID string) (*communities.Community, error) {
	if a.messenger == nil {
		return nil, ErrMessengerNotReady
	}
	return a.messenger.FetchCommunity(&protocol.FetchCommunityRequest{
		CommunityKey:    communityID,
		TryDatabase:     true,
		WaitForResponse: true,
	})
}
