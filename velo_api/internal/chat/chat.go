package chat

import "go.uber.org/fx"

var ChatModule = fx.Module("chat",
	fx.Provide(
		NewChatServiceServer,
	),
)
