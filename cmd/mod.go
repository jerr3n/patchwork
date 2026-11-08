package cmd

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jerr3n/patchwork/util"
)

// StrTime takes in something like 5d and spits out seconds
// e.g.
// 1y2mo3wk4d5h6m7s
func StrTime(in *string) time.Time {
	//var x = *in
	*in = strings.ToLower(*in)
	var downshift = strings.NewReplacer( // for ergonomics, if a user tries to do !D (in an attempt to do 1d), this will correct it.
		"!", "1",
		"@", "2",
		"#", "3",
		"$", "4",
		"%", "5",
		"^", "6",
		"&", "7",
		"*", "8",
		"(", "9",
		")", "0",
	)
	*in = downshift.Replace(*in)
	var dur = regexp.MustCompile(`(\d+)(y|yr|mo|w|wk|d|h|hr|min|m|s|sec)`)
	dur.FindAllStringSubmatch(*in, -1)
	t := time.Now()
	for _, m := range dur.FindAllStringSubmatch(*in, -1) {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			return time.Time{}
		}
		switch m[2] {
		case "y", "yr":
			t = t.AddDate(n, 0, 0)
		case "mo":
			t = t.AddDate(0, n, 0)
		case "w", "wk":
			t = t.AddDate(0, 0, 7*n)
		case "d":
			t = t.AddDate(0, 0, n)
		case "hr", "h":
			t = t.Add(time.Duration(n) * time.Hour)
		case "m", "min":
			t = t.Add(time.Duration(n) * time.Minute)
		case "s", "sec":
			t = t.Add(time.Duration(n) * time.Second)
		}
	}
	return t
}

func init() {
	register(&Command{
		Name:        "mod",
		Description: "Moderation Util",
		Permissions: new(util.PermModerateMembers),
		Contexts:    []util.InteractionContextType{util.ContextGuild},
		Subcommands: []*Command{
			{
				Name:        "timeout",
				Description: "Timeout a member",
				Args: []util.CommandOption{
					{Type: util.OptionUser, Name: "user", Description: "Who to time out", Required: true},
					{Type: util.OptionString, Name: "duration", Description: "How long to time out for", Required: false},
				},
				Run: func(ctx context.Context, c *Call) error {
					if c.Data.Resolved == nil {
						return errors.New("data not resolved")
					}
					u, _ := c.Args.Get("user")
					id, err := u.Snowflake()
					if err != nil {
						return err
					}
					d, _ := c.Args.Get("duration")
					s, err := d.String()
					if err != nil {
						return err
					}
					until := StrTime(&s)
					disableTimeout := false

					if d == nil {
						if m, ok := c.Data.Resolved.Members[id]; ok && m.CommunicationDisabledUntil != nil && m.CommunicationDisabledUntil.After(time.Now()) {
							disableTimeout = true
							entry := util.Audit{
								User:      id,
								Moderator: c.Interaction.Invoker().ID,
								Reason:    nil,
								Action:    util.ActionTimeout,
								At:        time.Now(),
								Until:     time.Now(),
							}
							_, err := c.Client.TimeoutMember(ctx, c.Interaction.GuildID, id, nil)
							if err != nil {
								return err
							}
							if err := c.Client.DB.WithContext(ctx).Create(&entry).Error; err != nil {
								return err
							}
							_, err = c.Client.Respond(ctx, c.Interaction, util.InteractionResponse{
								Type: util.ResponseChannelMessageWithSource,
								Data: &util.InteractionCallbackData{
									Content: fmt.Sprintf("Removed timeout from <@%v>.", id),
								},
							})
						}
					}

					_, err = c.Client.Respond(ctx, c.Interaction, util.InteractionResponse{
						Type: util.ResponseChannelMessageWithSource,
						Data: &util.InteractionCallbackData{
							Content: fmt.Sprintf("Timing out <@%v> until <t:%d:f>", id, until.Unix()),
						},
					})
					return err
				},
			},
		},
	})
}
