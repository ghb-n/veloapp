package main

import (
	"fmt"

	"github.com/bwmarrin/snowflake"
	"github.com/ghb-n/veloapp/veloapi/internal/auth"
	"github.com/ghb-n/veloapp/veloapi/internal/database"
	"go.uber.org/fx"
)

func main() {
	app := fx.New(
		auth.AuthModule,
		database.DatabaseModule,

		fx.Invoke(func(node *snowflake.Node) {
			id := node.Generate()
			fmt.Printf("Auth Module initialized! Test snowflake ID: %d\n", id)
		}),
	)

	app.Run()
}
