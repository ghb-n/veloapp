package idgen

import (
	"github.com/bwmarrin/snowflake"
	"github.com/ghb-n/veloapp/veloapi/internal/config"
	"go.uber.org/fx"
)

var Module = fx.Module("idgen", fx.Provide(New))

func New(cfg *config.Config) (*snowflake.Node, error) {
	return snowflake.NewNode(cfg.SnowflakeNodeID)
}
