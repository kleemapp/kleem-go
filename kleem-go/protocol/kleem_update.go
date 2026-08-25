package protocol

import "github.com/kleemapp/kleem-go/protocol/protobuf"

type UserKleem struct {
	PublicKey  string `json:"publicKey,omitempty"`
	KleemType int    `json:"kleemType"`
	Clock      uint64 `json:"clock"`
	CustomText string `json:"text"`
}

func ToUserKleem(msg *protobuf.KleemUpdate) UserKleem {
	return UserKleem{
		KleemType: int(msg.KleemType),
		Clock:      msg.Clock,
		CustomText: msg.CustomText,
	}
}
