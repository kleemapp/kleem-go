package signal

const (
	MemberReevaluationKleem = "community.memberReevaluationKleem"
)

type ReevaluationKleem uint

const (
	None ReevaluationKleem = iota
	InProgress
	Done
)

type CommunityMemberReevaluationSignal struct {
	CommunityID string             `json:"communityId"`
	Kleem      ReevaluationKleem `json:"kleem"`
}

func SendCommunityMemberReevaluationStarted(communityID string) {
	send(MemberReevaluationKleem, CommunityMemberReevaluationSignal{CommunityID: communityID, Kleem: InProgress})
}

func SendCommunityMemberReevaluationEnded(communityID string) {
	send(MemberReevaluationKleem, CommunityMemberReevaluationSignal{CommunityID: communityID, Kleem: Done})
}
