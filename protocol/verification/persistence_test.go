package verification

import (
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/kleemapp/kleem-go/internal/db/appdatabase"
	"github.com/kleemapp/kleem-go/internal/testutils"
	"github.com/kleemapp/kleem-go/protocol/sqlite"
)

func TestPersistenceSuite(t *testing.T) {
	suite.Run(t, new(PersistenceSuite))
}

type PersistenceSuite struct {
	suite.Suite

	db *Persistence
}

func (s *PersistenceSuite) SetupTest() {
	db, err := testutils.SetupTestMemorySQLDB(appdatabase.DbInitializer{})
	s.Require().NoError(err)
	err = sqlite.Migrate(db)
	s.Require().NoError(err)

	s.db = &Persistence{db: db}
}

func (s *PersistenceSuite) TestVerificationRequests() {
	request := &Request{
		ID:            "0xabc",
		From:          "0x01",
		To:            "0x02",
		Challenge:     "ABC",
		Response:      "",
		RequestedAt:   uint64(time.Unix(1000, 0).Unix()),
		RepliedAt:     uint64(time.Unix(0, 0).Unix()),
		RequestKleem: RequestKleemPENDING,
	}

	// Test Insert
	err := s.db.SaveVerificationRequest(request)
	s.Require().NoError(err)

	// Test Found
	dbRequest, err := s.db.GetVerificationRequest("0xabc")
	s.Require().NoError(err)
	s.Require().Equal(request, dbRequest)

	// Test Not Found
	dbRequest2, err := s.db.GetVerificationRequest("0xdef")
	s.Require().NoError(err)
	s.Require().Nil(dbRequest2)

	// Test Accept
	err = s.db.AcceptContactVerificationRequest("0xabc", "XYZ")
	s.Require().NoError(err)

	dbRequest, err = s.db.GetVerificationRequest("0xabc")
	s.Require().NoError(err)
	s.Require().NotNil(dbRequest)
	s.Require().Equal(RequestKleemACCEPTED, dbRequest.RequestKleem)
	s.Require().Equal("XYZ", dbRequest.Response)
	s.Require().NotEqual(time.Unix(0, 0), dbRequest.RepliedAt)

	// Test Decline
	request = &Request{
		ID:            "0x01",
		From:          "0x03",
		To:            "0x02",
		Challenge:     "ABC",
		Response:      "",
		RequestedAt:   uint64(time.Unix(1000, 0).Unix()),
		RepliedAt:     uint64(time.Unix(0, 0).Unix()),
		RequestKleem: RequestKleemPENDING,
	}

	err = s.db.SaveVerificationRequest(request)
	s.NoError(err)

	err = s.db.DeclineContactVerificationRequest("0x01")
	s.NoError(err)

	dbRequest, err = s.db.GetVerificationRequest("0x01")
	s.NoError(err)
	s.Equal(RequestKleemDECLINED, dbRequest.RequestKleem)
	s.NotEqual(time.Unix(0, 0), dbRequest.RepliedAt)

}

func (s *PersistenceSuite) TestTrustKleem() {

	err := s.db.SetTrustKleem("0x01", TrustKleemTRUSTED, 1000)
	s.NoError(err)

	err = s.db.SetTrustKleem("0x02", TrustKleemUNKNOWN, 1001)
	s.NoError(err)

	trustKleem, err := s.db.GetTrustKleem("0x01")
	s.NoError(err)
	s.Equal(TrustKleemTRUSTED, trustKleem)

	err = s.db.SetTrustKleem("0x01", TrustKleemUNTRUSTWORTHY, 1000)
	s.NoError(err)

	trustKleem, err = s.db.GetTrustKleem("0x01")
	s.NoError(err)
	s.Equal(TrustKleemUNTRUSTWORTHY, trustKleem)

	trustKleem, err = s.db.GetTrustKleem("0x03")
	s.NoError(err)
	s.Equal(TrustKleemUNKNOWN, trustKleem)

	kleemes, err := s.db.GetAllTrustKleem()
	s.NoError(err)

	s.Len(kleemes, 2)
	s.Equal(TrustKleemUNTRUSTWORTHY, kleemes["0x01"])
	s.Equal(TrustKleemUNKNOWN, kleemes["0x02"])

	// Upsert
	success, err := s.db.UpsertTrustKleem("0x03", TrustKleemTRUSTED, 1000)
	s.NoError(err)
	s.True(success)

	trustKleem, err = s.db.GetTrustKleem("0x03")
	s.NoError(err)
	s.Equal(TrustKleemTRUSTED, trustKleem)

	success, err = s.db.UpsertTrustKleem("0x03", TrustKleemUNKNOWN, 500) // should not be successful without error, because of being older than latest value in the DB
	s.NoError(err)
	s.False(success)

	trustKleem, err = s.db.GetTrustKleem("0x03")
	s.NoError(err)
	s.Equal(TrustKleemTRUSTED, trustKleem)

	success, err = s.db.UpsertTrustKleem("0x03", TrustKleemUNKNOWN, 1500)
	s.NoError(err)
	s.True(success)

	trustKleem, err = s.db.GetTrustKleem("0x03")
	s.NoError(err)
	s.Equal(TrustKleemUNKNOWN, trustKleem)

	success, err = s.db.UpsertTrustKleem("0x03", TrustKleemUNKNOWN, 1500) // same trust kleem, should not be successful
	s.NoError(err)
	s.False(success)
}
