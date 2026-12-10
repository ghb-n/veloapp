package idgen

import (
	"github.com/bwmarrin/snowflake"
	"github.com/ghb-n/veloapp/veloapi/internal/config"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

var Module = fx.Module("idgen", fx.Provide(New))

func New(cfg *config.Config, logger *zap.Logger) (*snowflake.Node, error) {
	if cfg.NodeIDRandom {
		logger.Warn("SNOWFLAKE_NODE_ID not set; using a random node id for this instance — set it explicitly in multi-instance deployments", zap.Int64("node_id", cfg.SnowflakeNodeID))
	}
	return snowflake.NewNode(cfg.SnowflakeNodeID)
}
