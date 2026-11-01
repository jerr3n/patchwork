package cmd

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/jerr3n/patchwork/util"
)

func init() {
	register(&Command{
		Name:        "stats",
		Description: "Show runtime stats",
		Permissions: new(util.PermAdministrator),
		Contexts:    []util.InteractionContextType{util.ContextGuild},
		Run: func(ctx context.Context, c *Call) error {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			lastGC := "never"
			if m.LastGC != 0 {
				lastGC = time.Since(time.Unix(0, int64(m.LastGC))).Round(time.Second).String() + " ago"
			}
			text := func(s string) util.Component {
				return util.Component{Type: util.ComponentTextDisplay, Content: s}
			}
			sep := util.Component{Type: util.ComponentSeparator}
			_, err := c.Client.Respond(ctx, c.Interaction, util.InteractionResponse{
				Type: util.ResponseChannelMessageWithSource,
				Data: &util.InteractionCallbackData{
					Flags: util.MessageFlagIsComponentsV2,
					Components: []util.Component{{
						Type: util.ComponentContainer,
						Components: []util.Component{
							text("## Runtime stats"),
							sep,
							text(fmt.Sprintf("**Goroutines:** %d", runtime.NumGoroutine())),
							sep,
							text(fmt.Sprintf("### Memory\n**Heap live:** %s\n**Heap in use:** %s\n**Heap reserved:** %s\n**Total from OS:** %s",
								mib(m.HeapAlloc), mib(m.HeapInuse), mib(m.HeapSys), mib(m.Sys))),
							sep,
							text(fmt.Sprintf("### GC\n**Cycles:** %d\n**Pause total:** %s\n**CPU:** %.2f%%\n**Last run:** %s",
								m.NumGC, time.Duration(m.PauseTotalNs), m.GCCPUFraction*100, lastGC)),
							sep,
							text(fmt.Sprintf("-# %s · <t:%d:R>", runtime.Version(), time.Now().Unix())),
						},
					}},
				},
			})
			return err
		},
	})
}

func mib(b uint64) string { return fmt.Sprintf("%.1f MiB", float64(b)/(1<<20)) }
