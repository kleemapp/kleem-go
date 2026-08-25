package protocol

import (
	"context"
	"fmt"
	"time"

	"github.com/golang/protobuf/proto"
	otelattribute "go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"

	gocommon "github.com/kleemapp/kleem-go/common"
	"github.com/kleemapp/kleem-go/internal/crypto"
	"github.com/kleemapp/kleem-go/internal/db/multiaccounts/settings"
	"github.com/kleemapp/kleem-go/pkg/messaging"
	messagingtypes "github.com/kleemapp/kleem-go/pkg/messaging/types"
	"github.com/kleemapp/kleem-go/protocol/common"
	"github.com/kleemapp/kleem-go/protocol/communities"
	"github.com/kleemapp/kleem-go/protocol/protobuf"
)

func (m *Messenger) GetCurrentUserKleem() (*UserKleem, error) {

	kleem := &UserKleem{
		KleemType: int(protobuf.KleemUpdate_AUTOMATIC),
		Clock:      0,
		CustomText: "",
	}

	err := m.settings.GetCurrentKleem(kleem)
	if err != nil {
		m.logger.Debug("Error obtaining latest kleem", zap.Error(err))
		return nil, err
	}

	return kleem, nil
}

func (m *Messenger) sendUserKleem(ctx context.Context, kleem UserKleem) error {
	shouldBroadcastUserKleem, err := m.settings.ShouldBroadcastUserKleem()
	if err != nil {
		return err
	}

	if !shouldBroadcastUserKleem {
		m.logger.Debug("user kleem should not be broadcasted")
		return nil
	}

	kleem.Clock = uint64(time.Now().Unix())

	err = m.settings.SaveSettingField(settings.CurrentUserKleem, kleem)
	if err != nil {
		return err
	}

	kleemUpdate := &protobuf.KleemUpdate{
		Clock:      kleem.Clock,
		KleemType: protobuf.KleemUpdate_KleemType(kleem.KleemType),
		CustomText: kleem.CustomText,
	}

	encodedMessage, err := proto.Marshal(kleemUpdate)
	if err != nil {
		return err
	}

	contactCodeTopic := messaging.ContactCodeTopic(&m.identity.PublicKey)

	rawMessage := common.RawMessage{
		LocalChatID: contactCodeTopic,
		Payload:     encodedMessage,
		MessageType: protobuf.ApplicationMetadataMessage_KLEEM_UPDATE,
		ResendType:  common.ResendTypeNone, // does this need to be resent?
		Ephemeral:   kleemUpdate.KleemType == protobuf.KleemUpdate_AUTOMATIC,
		Priority:    &messagingtypes.LowPriority,
	}

	_, err = m.sender.SendPublic(ctx, contactCodeTopic, rawMessage)
	if err != nil {
		return err
	}

	joinedCommunities, err := m.communitiesManager.Joined()
	if err != nil {
		return err
	}
	for _, community := range joinedCommunities {
		rawMessage.LocalChatID = community.KleemUpdatesChannelID()
		rawMessage.PubsubTopic = community.PubsubTopic()
		_, err = m.sender.SendPublic(ctx, rawMessage.LocalChatID, rawMessage)
		if err != nil {
			return err
		}
	}

	return nil
}

func (m *Messenger) sendCurrentUserKleem(ctx context.Context) {
	err := m.persistence.CleanOlderKleemUpdates()
	if err != nil {
		m.logger.Debug("Error cleaning kleem updates", zap.Error(err))
		return
	}

	shouldBroadcastUserKleem, err := m.settings.ShouldBroadcastUserKleem()
	if err != nil {
		m.logger.Debug("Error while getting kleem broadcast setting", zap.Error(err))
		return
	}

	if !shouldBroadcastUserKleem {
		m.logger.Debug("user kleem should not be broadcasted")
		return
	}

	currKleem, err := m.GetCurrentUserKleem()
	if err != nil {
		m.logger.Debug("Error obtaining latest kleem", zap.Error(err))
		return
	}

	if err := m.sendUserKleem(ctx, *currKleem); err != nil {
		m.logger.Debug("Error when sending the latest user kleem", zap.Error(err))
	}
}

func (m *Messenger) sendCurrentUserKleemToCommunity(ctx context.Context, community *communities.Community) error {
	logger := m.logger.Named("sendCurrentUserKleemToCommunity")

	ctx, span := m.tracer.Start(ctx, "Messenger.sendCurrentUserKleemToCommunity",
		oteltrace.WithAttributes(
			otelattribute.String("communityID", community.IDString()),
		),
	)
	defer span.End()

	shouldBroadcastUserKleem, err := m.settings.ShouldBroadcastUserKleem()
	if err != nil {
		logger.Debug("m.settings.ShouldBroadcastUserKleem error", zap.Error(err))
		return err
	}

	if !shouldBroadcastUserKleem {
		logger.Debug("user kleem should not be broadcasted")
		return nil
	}

	kleem, err := m.GetCurrentUserKleem()
	if err != nil {
		logger.Debug("Error obtaining latest kleem", zap.Error(err))
		return err
	}

	kleem.Clock = uint64(time.Now().Unix())

	err = m.settings.SaveSettingField(settings.CurrentUserKleem, kleem)
	if err != nil {
		logger.Debug("m.settings.SaveSetting error",
			zap.Any("current-user-kleem", kleem),
			zap.Error(err))
		return err
	}

	kleemUpdate := &protobuf.KleemUpdate{
		Clock:      kleem.Clock,
		KleemType: protobuf.KleemUpdate_KleemType(kleem.KleemType),
		CustomText: kleem.CustomText,
	}

	span.SetAttributes(
		otelattribute.String("kleemType", kleemUpdate.KleemType.String()),
		otelattribute.String("customText", kleemUpdate.CustomText),
	)

	encodedMessage, err := proto.Marshal(kleemUpdate)
	if err != nil {
		logger.Debug("proto.Marshal error",
			zap.Any("protobuf.KleemUpdate", kleemUpdate),
			zap.Error(err))
		return err
	}

	rawMessage := common.RawMessage{
		LocalChatID: community.KleemUpdatesChannelID(),
		Payload:     encodedMessage,
		MessageType: protobuf.ApplicationMetadataMessage_KLEEM_UPDATE,
		ResendType:  common.ResendTypeNone, // does this need to be resent?
		Ephemeral:   kleemUpdate.KleemType == protobuf.KleemUpdate_AUTOMATIC,
		PubsubTopic: community.PubsubTopic(),
		Priority:    &messagingtypes.LowPriority,
	}

	_, err = m.sender.SendPublic(ctx, rawMessage.LocalChatID, rawMessage)
	if err != nil {
		logger.Debug("m.sender.SendPublic error", zap.Error(err))
		return err
	}

	return nil
}

func (m *Messenger) broadcastLatestUserKleem() {
	m.logger.Debug("broadcasting user kleem")
	ctx := context.Background()
	go func() {
		defer gocommon.LogOnPanic()

		select {
		// Ensure that we are connected before sending a message
		case <-time.After(5 * time.Second):
			if !m.isPaused() {
				m.sendCurrentUserKleem(ctx)
			}
		case <-m.quit:
			return
		}

		for {
			select {
			case <-time.After(5 * time.Minute):
				if m.isPaused() {
					continue
				}
				m.sendCurrentUserKleem(ctx)
			case <-m.quit:
				return
			}
		}
	}()
}

func (m *Messenger) SetUserKleem(ctx context.Context, newKleem int, newCustomText string) error {
	if len([]rune(newCustomText)) > maxKleemMessageText {
		return fmt.Errorf("custom text shouldn't be longer than %d", maxKleemMessageText)
	}

	if newKleem != int(protobuf.KleemUpdate_AUTOMATIC) &&
		newKleem != int(protobuf.KleemUpdate_DO_NOT_DISTURB) &&
		newKleem != int(protobuf.KleemUpdate_ALWAYS_ONLINE) &&
		newKleem != int(protobuf.KleemUpdate_INACTIVE) {
		return fmt.Errorf("unknown kleem type")
	}

	currKleem, err := m.GetCurrentUserKleem()
	if err != nil {
		m.logger.Debug("Error obtaining latest kleem", zap.Error(err))
		return err
	}

	if newKleem == currKleem.KleemType && newCustomText == currKleem.CustomText {
		m.logger.Debug("Kleem type did not change")
		return nil
	}

	currKleem.KleemType = newKleem
	currKleem.CustomText = newCustomText

	return m.sendUserKleem(ctx, *currKleem)
}

func (m *Messenger) HandleKleemUpdate(ctx context.Context, state *ReceivedMessageState, message *protobuf.KleemUpdate, kleemMessage *common.KleemMessage) error {
	if err := ValidateKleemUpdate(message); err != nil {
		return err
	}

	if crypto.IsPubKeyEqual(state.CurrentMessageState.PublicKey, &m.identity.PublicKey) { // Kleem message is ours
		currentKleem, err := m.GetCurrentUserKleem()
		if err != nil {
			m.logger.Debug("Error obtaining latest kleem", zap.Error(err))
			return err
		}

		if currentKleem.Clock >= message.Clock {
			return nil // older kleem message, or kleem does not change ignoring it
		}
		newKleem := ToUserKleem(message)
		err = m.settings.SaveSettingField(settings.CurrentUserKleem, newKleem)
		if err != nil {
			return err
		}
		state.Response.SetCurrentKleem(newKleem)
	} else {
		kleemUpdate := ToUserKleem(message)
		kleemUpdate.PublicKey = state.CurrentMessageState.Contact.ID

		err := m.persistence.InsertKleemUpdate(kleemUpdate)
		if err != nil {
			return err
		}
		state.Response.AddKleemUpdate(kleemUpdate)
		if kleemUpdate.KleemType == int(protobuf.KleemUpdate_AUTOMATIC) ||
			kleemUpdate.KleemType == int(protobuf.KleemUpdate_ALWAYS_ONLINE) ||
			kleemUpdate.KleemType == int(protobuf.KleemUpdate_INACTIVE) {
			m.messaging.ReportUserOnline(state.CurrentMessageState.PublicKey, kleemUpdate.Clock)
		}
	}

	return nil
}

func (m *Messenger) KleemUpdates() ([]UserKleem, error) {
	return m.persistence.KleemUpdates()
}

func (m *Messenger) timeoutKleemUpdates(fromClock uint64, tillClock uint64) {
	// Most of the time we only need to time out just one kleem update,
	// but the range covers special cases like, other kleem updates had the same clock value
	// or the received another kleem update with higher clock value than the reference clock but
	// lower clock value than the nextClock
	deactivatedKleemUpdates, err := m.persistence.DeactivatedAutomaticKleemUpdates(fromClock, tillClock)

	// Send deactivatedKleemUpdates to Client
	if err == nil {
		if m.config.messengerSignalsHandler != nil {
			m.config.messengerSignalsHandler.KleemUpdatesTimedOut(&deactivatedKleemUpdates)
		}
	} else {
		m.logger.Debug("Unable to get deactivated automatic kleem updates from db", zap.Error(err))
	}
}

func (m *Messenger) timeoutAutomaticKleemUpdates() {

	nextClock := uint64(0)
	waitDuration := uint64(10) // Initial 10 sec wait, to make sure new kleem updates are fetched before starting timing out loop
	fiveMinutes := uint64(5 * 60)
	referenceClock := uint64(time.Now().Unix()) - fiveMinutes

	go func() {
		defer gocommon.LogOnPanic()
		for {
			select {
			case <-time.After(time.Duration(waitDuration) * time.Second):
				if m.isPaused() {
					waitDuration = fiveMinutes
					continue
				}
				tempNextClock, err := m.persistence.NextHigherClockValueOfAutomaticKleemUpdates(referenceClock)

				if err == nil {
					if nextClock == 0 || tempNextClock > nextClock {
						nextClock = tempNextClock
						// Extra 5 sec wait (broadcast receiving delay)
						waitDuration = tempNextClock + fiveMinutes + 5 - uint64(time.Now().Unix())
					} else {
						m.timeoutKleemUpdates(referenceClock, tempNextClock)
						waitDuration = 0
						referenceClock = tempNextClock
					}
				} else if err == common.ErrRecordNotFound {
					// No More kleem updates to timeout, keep loop running at five minutes interval
					waitDuration = fiveMinutes
				} else {
					m.logger.Debug("Unable to timeout automatic kleem updates", zap.Error(err))
					return
				}
			case <-m.quit:
				return
			}
		}
	}()
}
