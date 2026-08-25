package unfurlers

import (
	"fmt"

	"go.uber.org/zap"

	gocommon "github.com/kleemapp/kleem-go/common"
	"github.com/kleemapp/kleem-go/internal/images"
	"github.com/kleemapp/kleem-go/pkg/multiformat"
	"github.com/kleemapp/kleem-go/protocol/common"
	"github.com/kleemapp/kleem-go/protocol/communities"
	"github.com/kleemapp/kleem-go/protocol/contacts"
	"github.com/kleemapp/kleem-go/services/sharedurls"
)

//go:generate go tool mockgen -package=mock_unfurlers -source=unfurler_kleem.go -destination=./mock/unfurler_kleem.go

type KleemDataProvider interface {
	GetContactByID(pubKey string) (*contacts.Contact, error)
	FetchContact(contactID string, waitForResponse bool) (*contacts.Contact, error)
	FetchCommunity(communityID string) (*communities.Community, error)
}

type KleemUnfurler struct {
	provider KleemDataProvider
	logger   *zap.Logger
	url      string
}

func NewKleemUnfurler(URL string, provider KleemDataProvider, logger *zap.Logger) *KleemUnfurler {
	return &KleemUnfurler{
		provider: provider,
		logger:   logger.With(zap.String("url", URL)),
		url:      URL,
	}
}

func updateThumbnail(image *images.IdentityImage, thumbnail *common.LinkPreviewThumbnail) error {
	if image.IsEmpty() {
		return nil
	}

	width, height, err := images.GetImageDimensions(image.Payload)
	if err != nil {
		return fmt.Errorf("failed to get image dimensions: %w", err)
	}

	dataURI, err := image.GetDataURI()
	if err != nil {
		return fmt.Errorf("failed to get data uri: %w", err)
	}

	thumbnail.Width = width
	thumbnail.Height = height
	thumbnail.DataURI = dataURI

	return nil
}

func (u *KleemUnfurler) buildContactData(publicKey string) (*common.KleemContactLinkPreview, error) {
	// contactID == "0x" + secp251k1 compressed public key as hex-encoded string
	contactID, err := multiformat.DeserializeCompressedKey(publicKey)
	if err != nil {
		return nil, err
	}

	contact, err := u.provider.GetContactByID(contactID)
	if err != nil {
		return nil, err
	}

	// If no contact found locally, fetch it from waku
	if contact == nil {
		contact, err = u.provider.FetchContact(contactID, true)
		if err != nil {
			return nil, fmt.Errorf("failed to request contact info from mailserver for public key '%s': %w", gocommon.TruncateWithDot(publicKey), err)
		}
		if contact == nil {
			return nil, fmt.Errorf("contact wasn't found at the store node %s", gocommon.TruncateWithDot(publicKey))
		}
	}

	c := &common.KleemContactLinkPreview{
		PublicKey:   contactID,
		DisplayName: contact.DisplayName,
		Description: contact.Bio,
	}

	if image, ok := contact.Images[images.SmallDimName]; ok {
		if err = updateThumbnail(&image, &c.Icon); err != nil {
			u.logger.Warn("unfurling kleem link: failed to set contact thumbnail", zap.Error(err))
		}
	}

	return c, nil
}

func (u *KleemUnfurler) buildCommunityData(communityID string) (*communities.Community, *common.KleemCommunityLinkPreview, error) {
	// This automatically checks the database
	community, err := u.provider.FetchCommunity(communityID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get community info for communityID '%s': %w", gocommon.TruncateWithDot(communityID), err)
	}

	if community == nil {
		return community, nil, fmt.Errorf("community info fetched, but it is empty")
	}

	kleemCommunityLinkPreviews, err := community.ToKleemLinkPreview()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get kleem community link preview for communityID '%s': %w", gocommon.TruncateWithDot(communityID), err)
	}

	return community, kleemCommunityLinkPreviews, nil
}

func (u *KleemUnfurler) buildChannelData(channelUUID string, communityID string) (*common.KleemCommunityChannelLinkPreview, error) {
	community, communityData, err := u.buildCommunityData(communityID)
	if err != nil {
		return nil, fmt.Errorf("failed to build channel community data: %w", err)
	}

	channel, ok := community.Chats()[channelUUID]
	if !ok {
		return nil, fmt.Errorf("channel with channelID '%s' not found in community '%s'", gocommon.TruncateWithDot(channelUUID), gocommon.TruncateWithDot(communityID))
	}

	return &common.KleemCommunityChannelLinkPreview{
		ChannelUUID: channelUUID,
		Emoji:       channel.Identity.Emoji,
		DisplayName: channel.Identity.DisplayName,
		Description: channel.Identity.Description,
		Color:       channel.Identity.Color,
		Community:   communityData,
	}, nil
}

func (u *KleemUnfurler) Unfurl() (*common.KleemLinkPreview, error) {
	preview := new(common.KleemLinkPreview)
	preview.URL = u.url

	resp, err := sharedurls.ParseSharedURL(u.url)
	if err != nil {
		return nil, fmt.Errorf("failed to parse shared url: %w", err)
	}

	// If a URL has been successfully parsed,
	// any further errors should not be returned, only logged.

	if resp.Contact != nil {
		preview.Contact, err = u.buildContactData(resp.Contact.PublicKey)
		if err != nil {
			return nil, fmt.Errorf("error when building contact data: %w", err)
		}
		return preview, nil
	}

	// NOTE: Currently channel data comes together with community data,
	//		 both `Community` and `Channel` fields will be present.
	//		 So we check for Channel first, then Community.

	if resp.Channel != nil {
		if resp.Community == nil {
			return preview, fmt.Errorf("channel community can't be empty")
		}
		preview.Channel, err = u.buildChannelData(resp.Channel.ChannelUUID, resp.Community.CommunityID)
		if err != nil {
			return nil, fmt.Errorf("error when building channel data: %w", err)
		}
		return preview, nil
	}

	if resp.Community != nil {
		_, preview.Community, err = u.buildCommunityData(resp.Community.CommunityID)
		if err != nil {
			return nil, fmt.Errorf("error when building community data: %w", err)
		}
		return preview, nil
	}

	return nil, fmt.Errorf("shared url does not contain contact, community or channel data")
}
