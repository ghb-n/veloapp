package main

import (
	"os"

	"github.com/ghb-n/veloapp/veloapi/internal/auth"
	"github.com/ghb-n/veloapp/veloapi/internal/chat"
	"github.com/ghb-n/veloapp/veloapi/internal/config"
	"github.com/ghb-n/veloapp/veloapi/internal/database"
	"github.com/ghb-n/veloapp/veloapi/internal/idgen"
	"github.com/ghb-n/veloapp/veloapi/internal/logging"
	"github.com/ghb-n/veloapp/veloapi/internal/presence"
	"github.com/ghb-n/veloapp/veloapi/internal/server"
	"go.uber.org/fx"
)

func main() {
	app := fx.New(
		config.ConfigModule,
		logging.Module,
		idgen.Module,
		database.DatabaseModule,
		auth.AuthModule,
		chat.ChatModule,
		presence.PresenceModule,
		server.ServerModule,
	)
	if err := app.Err(); err != nil {
		os.Exit(1)
	}
	app.Run()
}
