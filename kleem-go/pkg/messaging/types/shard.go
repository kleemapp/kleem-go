package types

import (
	wakuproto "github.com/waku-org/go-waku/waku/v2/protocol"

	wakuv "github.com/kleemapp/kleem-go/pkg/messaging/waku"
)

type Shard struct {
	Cluster uint16 `json:"cluster"`
	Index   uint16 `json:"index"`
}

func (s *Shard) PubsubTopic() string {
	if s == nil {
		return ""
	}

	wakuv2Shard := wakuv.Shard{
		Cluster: s.Cluster,
		Index:   s.Index,
	}

	return wakuv2Shard.PubsubTopic()
}

const MainKleemShardCluster = 28
const DefaultShardIndex = 0
const NonProtectedShardIndex = 1

func DefaultShardPubsubTopic() string {
	return wakuproto.NewStaticShardingPubsubTopic(MainKleemShardCluster, DefaultShardIndex).String()
}

func DefaultShard() *Shard {
	return &Shard{
		Cluster: MainKleemShardCluster,
		Index:   DefaultShardIndex,
	}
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
