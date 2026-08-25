package wakuv2

import (
	wakuproto "github.com/waku-org/go-waku/waku/v2/protocol"
)

type Shard struct {
	Cluster uint16 `json:"cluster"`
	Index   uint16 `json:"index"`
}

func (s *Shard) PubsubTopic() string {
	if s != nil {
		return wakuproto.NewStaticShardingPubsubTopic(s.Cluster, s.Index).String()
	}
	return ""
}

const MainKleemShardCluster = 28
const DefaultShardIndex = 0
const NonProtectedShardIndex = 1

func DefaultShardPubsubTopic() string {
	return wakuproto.NewStaticShardingPubsubTopic(MainKleemShardCluster, DefaultShardIndex).String()
}

func DefaultNonProtectedShard() *Shard {
	return &Shard{
		Cluster: MainKleemShardCluster,
		Index:   NonProtectedShardIndex,
	}
}

// TODO this is used only for community control messages, we need to stop using it once migration is done
func DefaultNonProtectedPubsubTopic() string {
	return DefaultNonProtectedShard().PubsubTopic()
}
