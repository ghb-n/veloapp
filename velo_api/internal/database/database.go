package database

import (
	"context"
	"fmt"

	"github.com/ghb-n/veloapp/veloapi/internal/config"
	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"
)

var DatabaseModule = fx.Module("database",
	// 1. Pass config module directly, not via fx.Provide
	config.ConfigModule,

	// 2. Provide the database connection constructor
	fx.Provide(NewDatabaseConn),
)

// NewDatabaseConn returns *pgx.Conn so other modules can inject it
func NewDatabaseConn(lc fx.Lifecycle, cfg *config.Config) (*pgx.Conn, error) {
	ctx := context.Background()

	conn, err := pgx.Connect(ctx, cfg.DatabaseUrl)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	// Use fx.Lifecycle to cleanly close the connection when the app stops
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			fmt.Println("Connected to Database")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return conn.Close(ctx)
		},
	})

	return conn, nil
}
