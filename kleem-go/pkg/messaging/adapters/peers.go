package adapters

import (
	"github.com/kleemapp/kleem-go/pkg/messaging/types"
	wakutypes "github.com/kleemapp/kleem-go/pkg/messaging/waku/types"
)

func FromWakuPeerStats(wakuPeers wakutypes.PeerStats) types.PeerStats {
	peerStats := make(types.PeerStats)
	for id, peer := range wakuPeers {
		peerStats[id] = types.Peer{
			Protocols: peer.Protocols,
			Addresses: peer.Addresses,
		}
	}
	return peerStats
}
