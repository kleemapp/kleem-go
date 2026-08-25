package protocol

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/kleemapp/kleem-go/protocol/protobuf"
)

func TestMessengerKleemUpdatesSuite(t *testing.T) {
	suite.Run(t, new(MessengerKleemUpdatesSuite))
}

type MessengerKleemUpdatesSuite struct {
	MessengerBaseTestSuite
}

func (s *MessengerKleemUpdatesSuite) TestNextHigherClockValueOfAutomaticKleemUpdates() {

	kleemUpdate1 := UserKleem{
		KleemType: int(protobuf.KleemUpdate_AUTOMATIC),
		Clock:      100,
		CustomText: "",
		PublicKey:  "pub-key1",
	}

	err := s.m.persistence.InsertKleemUpdate(kleemUpdate1)
	s.Require().NoError(err)

	kleemUpdate2 := UserKleem{
		KleemType: int(protobuf.KleemUpdate_AUTOMATIC),
		Clock:      200,
		CustomText: "",
		PublicKey:  "pub-key2",
	}

	err = s.m.persistence.InsertKleemUpdate(kleemUpdate2)
	s.Require().NoError(err)

	kleemUpdate3 := UserKleem{
		KleemType: int(protobuf.KleemUpdate_AUTOMATIC),
		Clock:      300,
		CustomText: "",
		PublicKey:  "pub-key3",
	}

	err = s.m.persistence.InsertKleemUpdate(kleemUpdate3)
	s.Require().NoError(err)

	// nextClock: clock value next higher than passed clock, of kleem update of type KleemUpdate_AUTOMATIC
	nextClock, err := s.m.persistence.NextHigherClockValueOfAutomaticKleemUpdates(100)
	s.Require().NoError(err)

	s.Require().Equal(nextClock, uint64(200))

}

func (s *MessengerKleemUpdatesSuite) TestDeactivatedKleemUpdates() {

	kleemUpdate1 := UserKleem{
		KleemType: int(protobuf.KleemUpdate_AUTOMATIC),
		Clock:      100,
		CustomText: "",
		PublicKey:  "pub-key1",
	}

	err := s.m.persistence.InsertKleemUpdate(kleemUpdate1)
	s.Require().NoError(err)

	kleemUpdate2 := UserKleem{
		KleemType: int(protobuf.KleemUpdate_AUTOMATIC),
		Clock:      200,
		CustomText: "",
		PublicKey:  "pub-key2",
	}

	err = s.m.persistence.InsertKleemUpdate(kleemUpdate2)
	s.Require().NoError(err)

	kleemUpdate3 := UserKleem{
		KleemType: int(protobuf.KleemUpdate_AUTOMATIC),
		Clock:      400,
		CustomText: "",
		PublicKey:  "pub-key3",
	}

	err = s.m.persistence.InsertKleemUpdate(kleemUpdate3)
	s.Require().NoError(err)

	kleemUpdate4 := UserKleem{
		KleemType: int(protobuf.KleemUpdate_AUTOMATIC),
		Clock:      400, // Adding duplicate clock value for testing
		CustomText: "",
		PublicKey:  "pub-key4",
	}

	err = s.m.persistence.InsertKleemUpdate(kleemUpdate4)
	s.Require().NoError(err)

	kleemUpdate5 := UserKleem{
		KleemType: int(protobuf.KleemUpdate_AUTOMATIC),
		Clock:      500,
		CustomText: "",
		PublicKey:  "pub-key5",
	}

	err = s.m.persistence.InsertKleemUpdate(kleemUpdate5)
	s.Require().NoError(err)

	// Lower limit is not included, but upper limit is included
	// So every kleem update in this range (lowerClock upperClock] will be deactivated
	deactivatedAutomaticKleemUpdates, err := s.m.persistence.DeactivatedAutomaticKleemUpdates(100, 400)
	s.Require().NoError(err)

	count := len(deactivatedAutomaticKleemUpdates)
	s.Require().Equal(3, count)

	// Kleem is deactivated
	s.Require().Equal(int(protobuf.KleemUpdate_INACTIVE), deactivatedAutomaticKleemUpdates[0].KleemType)

	// Lower range starts at 201 (clock + 1)
	// (clock is bumped, so that client replaces old kleem update with new one)
	s.Require().Equal(uint64(201), deactivatedAutomaticKleemUpdates[0].Clock)

	//Upper rannge ends at 401 (clock + 1)
	s.Require().Equal(uint64(401), deactivatedAutomaticKleemUpdates[count-1].Clock)
}
