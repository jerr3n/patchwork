package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/jerr3n/patchwork/util"
)

func init() {
	register(&Command{
		Name:        "ping",
		Description: "Check bot latency",
		Run: func(ctx context.Context, c *Call) error {
			init := time.Now().UnixMilli()
			_, err := c.Client.Respond(ctx, c.Interaction, util.InteractionResponse{
				Type: util.ResponseChannelMessageWithSource,
				Data: &util.InteractionCallbackData{Content: "Measuring..."},
			})
			if err != nil {
				return err
			}
			done := time.Now().UnixMilli()
			latency := done - init
			_, err = c.Client.EditResponse(ctx, c.Interaction, util.MessageEdit{
				Content: new(fmt.Sprintf("Pong! %dms", latency)),
			})
			return err
		},
	})
}
