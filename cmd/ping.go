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
			err := EmbedSend(ctx, *c, []util.Component{
				Text("Measuring..."),
			}, util.Component{
				Type: util.ComponentContainer,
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
