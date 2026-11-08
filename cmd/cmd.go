// Package cmd defines the bot's application commands and routes interactions
// to them.
package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/jerr3n/patchwork/util"
)

// Command is a command or subcommand. A command with Subcommands is only a
// container: Discord never invokes it directly, so it has no Run or Args.
// Commands nest at most three deep (command > group > subcommand).
type Command struct {
	Name        string
	Description string // leave empty for user and message commands

	// Type defaults to a slash command. Top level only.
	Type util.ApplicationCommandType

	// Permissions a member needs to use the command; nil allows everyone.
	// On a top-level command Discord enforces this and server admins can
	// override it per role, user, or channel. Discord has no permissions for
	// subcommands, so on a subcommand the bot checks it before Run instead,
	// and admin overrides don't apply. Not checked outside guilds.
	Permissions *util.Permissions

	// Where the command can be used. Top level only.
	Contexts         []util.InteractionContextType
	IntegrationTypes []util.IntegrationType
	NSFW             bool

	Args        []util.CommandOption
	Run         func(ctx context.Context, c *Call) error
	Subcommands []*Command
}

// Call is one invocation of a command.
type Call struct {
	Client      *util.Client
	Interaction *util.Interaction
	Data        *util.CommandInteractionData
	Path        []string // names from the top-level command down to the one being run
	Args        Args     // options passed to the command being run
}

// Args are the options passed to a command.
type Args []util.CommandInteractionOption

// Get finds an option by name. Optional options are absent when unset.
func (a Args) Get(name string) (*util.CommandInteractionOption, bool) {
	for i := range a {
		if a[i].Name == name {
			return &a[i], true
		}
	}
	return nil, false
}

type key struct {
	typ  util.ApplicationCommandType
	name string
}

var commands = map[key]*Command{}

// register adds a top-level command. It panics on an invalid definition, since
// commands are registered from init.
func register(c *Command) {
	if c.Type == 0 {
		c.Type = util.CommandChatInput
	}
	if err := c.validate(c.Name, 0); err != nil {
		panic(err)
	}
	k := key{c.Type, c.Name}
	if _, ok := commands[k]; ok {
		panic(fmt.Sprintf("cmd %s: registered twice", c.Name))
	}
	commands[k] = c
}

func (c *Command) validate(path string, depth int) error {
	switch {
	case c.Name == "":
		return fmt.Errorf("cmd %s: subcommand has no name", path)
	case len(c.Subcommands) > 0 && (c.Run != nil || len(c.Args) > 0):
		return fmt.Errorf("cmd %s: has subcommands, so it can't have Run or Args", path)
	case len(c.Subcommands) == 0 && c.Run == nil:
		return fmt.Errorf("cmd %s: has no Run", path)
	case len(c.Subcommands) > 0 && c.Type != util.CommandChatInput && depth == 0:
		return fmt.Errorf("cmd %s: only slash commands can have subcommands", path)
	case len(c.Subcommands) > 0 && depth == 2:
		return fmt.Errorf("cmd %s: subcommands nest at most two levels", path)
	case depth > 0 && (c.Type != 0 || c.Contexts != nil || c.IntegrationTypes != nil || c.NSFW):
		return fmt.Errorf("cmd %s: Type, Contexts, IntegrationTypes, and NSFW are top level only", path)
	}
	for _, s := range c.Subcommands {
		if err := s.validate(path+" "+s.Name, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (c *Command) sub(name string) *Command {
	for _, s := range c.Subcommands {
		if s.Name == name {
			return s
		}
	}
	return nil
}

func Text(s string) util.Component {
	return util.Component{Type: util.ComponentTextDisplay, Content: s}
}

func EmbedSend(ctx context.Context, c Call, cmps []util.Component, parent util.Component) error {
	shadow := parent
	shadow.Components = cmps
	_, err := c.Client.Respond(ctx, c.Interaction, util.InteractionResponse{
		Type: util.ResponseChannelMessageWithSource,
		Data: &util.InteractionCallbackData{
			Flags:      util.MessageFlagIsComponentsV2,
			Components: []util.Component{shadow},
		},
	})
	return err
}

func (c *Command) options() []util.CommandOption {
	if len(c.Subcommands) == 0 {
		return c.Args
	}
	opts := make([]util.CommandOption, 0, len(c.Subcommands))
	for _, s := range c.Subcommands {
		t := util.OptionSubCommand
		if len(s.Subcommands) > 0 {
			t = util.OptionSubCommandGroup
		}
		opts = append(opts, util.CommandOption{
			Type:        t,
			Name:        s.Name,
			Description: s.Description,
			Options:     s.options(),
		})
	}
	return opts
}

// Definitions returns every registered command in the shape Discord expects.
func Definitions() []util.ApplicationCommand {
	defs := make([]util.ApplicationCommand, 0, len(commands))
	for _, c := range commands {
		defs = append(defs, util.ApplicationCommand{
			Type:                     c.Type,
			Name:                     c.Name,
			Description:              c.Description,
			Options:                  c.options(),
			DefaultMemberPermissions: c.Permissions,
			NSFW:                     c.NSFW,
			IntegrationTypes:         c.IntegrationTypes,
			Contexts:                 c.Contexts,
		})
	}
	return defs
}

// Handle runs the command an application command interaction asks for.
func Handle(ctx context.Context, client *util.Client, i *util.Interaction) error {
	d, err := i.CommandData()
	if err != nil {
		return err
	}
	c, ok := commands[key{d.Type, d.Name}]
	if !ok {
		return fmt.Errorf("cmd: unknown command %q", d.Name)
	}
	path, args := []string{c.Name}, Args(d.Options)
	for len(c.Subcommands) > 0 {
		// The chosen subcommand or group arrives as the only option.
		if len(args) != 1 {
			return fmt.Errorf("cmd %s: expected a subcommand", strings.Join(path, " "))
		}
		s := c.sub(args[0].Name)
		if s == nil {
			return fmt.Errorf("cmd %s: unknown subcommand %q", strings.Join(path, " "), args[0].Name)
		}
		c, path, args = s, append(path, s.Name), args[0].Options
		if !allowed(i, c.Permissions) {
			_, err := client.Respond(ctx, i, util.InteractionResponse{
				Type: util.ResponseChannelMessageWithSource,
				Data: &util.InteractionCallbackData{
					Content: "You don't have permission to use this command.",
					Flags:   util.MessageFlagEphemeral,
				},
			})
			return err
		}
	}
	return c.Run(ctx, &Call{Client: client, Interaction: i, Data: d, Path: path, Args: args})
}

func allowed(i *util.Interaction, need *util.Permissions) bool {
	if need == nil || i.Member == nil || i.Member.Permissions == nil {
		return true
	}
	return i.Member.Permissions.Has(*need)
}
