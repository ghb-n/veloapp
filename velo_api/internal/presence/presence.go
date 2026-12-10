package presence

import "go.uber.org/fx"

var PresenceModule = fx.Module("presence",
	fx.Provide(
		NewPresenceServiceServer,
	),
)
