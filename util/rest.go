package util

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"time"

	"gorm.io/gorm"
)

// Client makes REST calls as the bot.
type Client struct {
	Token string
	DB    *gorm.DB
}

// API sends a JSON request to the Discord REST API as the bot.
func (c *Client) API(ctx context.Context, method, path string, body any) error {
	return Do(ctx, method, path, "Bot "+c.Token, body, nil)
}

func (c *Client) TimeoutMember(ctx context.Context, guildID, userID Snowflake, until *time.Time) (*Member, error) {
	body := struct {
		Until *time.Time `json:"communication_disabled_until"`
	}{until}
	var out Member
	err := Do(ctx, "PATCH", "/guilds/"+guildID.String()+"/members/"+userID.String(), "Bot "+c.Token, body, &out)
	return &out, err
}

// Do sends a request with auth as the full Authorization header ("Bot ...",
// "Bearer ...", or empty). A nil body sends none; a non-nil out receives the
// response.
func Do(ctx context.Context, method, path, auth string, body, out any) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, APIBase+path, r)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		var e APIError
		if err := json.UnmarshalRead(resp.Body, &e); err != nil {
			return fmt.Errorf("discord: %s %s: %s", method, path, resp.Status)
		}
		return &e
	}
	if out != nil {
		return json.UnmarshalRead(resp.Body, out)
	}
	return nil
}

// Respond sends the initial response to an interaction and returns the message
// it created. The message is nil for response types that don't create one,
// such as deferred responses, modals, and autocomplete results.
//
// It must be called within 3 seconds of receiving the interaction. The
// interaction's own token authorizes it, not the bot's.
func (c *Client) Respond(ctx context.Context, i *Interaction, r InteractionResponse) (*Message, error) {
	var out InteractionCallbackResponse
	err := Do(ctx, "POST", "/interactions/"+i.ID.String()+"/"+i.Token+"/callback?with_response=true", "", r, &out)
	if err != nil || out.Resource == nil {
		return nil, err
	}
	return out.Resource.Message, nil
}

func originalResponsePath(i *Interaction) string {
	return "/webhooks/" + i.ApplicationID.String() + "/" + i.Token + "/messages/@original"
}

// EditResponse edits the response to an interaction, including ephemeral
// ones, and fills in deferred responses. It works for 15 minutes after the
// interaction was received.
func (c *Client) EditResponse(ctx context.Context, i *Interaction, m MessageEdit) (*Message, error) {
	var out Message
	err := Do(ctx, "PATCH", originalResponsePath(i), "", m, &out)
	return &out, err
}

func messagesPath(channelID Snowflake) string {
	return "/channels/" + channelID.String() + "/messages"
}

// SendMessage posts a message to a channel and returns it. The bot needs
// View Channel and Send Messages there.
func (c *Client) SendMessage(ctx context.Context, channelID Snowflake, m MessageCreate) (*Message, error) {
	var out Message
	err := Do(ctx, "POST", messagesPath(channelID), "Bot "+c.Token, m, &out)
	return &out, err
}

// EditMessage changes a message and returns the updated copy. The bot can edit
// the content of its own messages only.
func (c *Client) EditMessage(ctx context.Context, channelID, messageID Snowflake, m MessageEdit) (*Message, error) {
	var out Message
	err := Do(ctx, "PATCH", messagesPath(channelID)+"/"+messageID.String(), "Bot "+c.Token, m, &out)
	return &out, err
}

func commandPermissionsPath(appID, guildID Snowflake) string {
	return "/applications/" + appID.String() + "/guilds/" + guildID.String() + "/commands/"
}

// GetGuildCommandPermissions lists the overwrites for every command in a guild
// that has any.
func (c *Client) GetGuildCommandPermissions(ctx context.Context, appID, guildID Snowflake) ([]GuildCommandPermissions, error) {
	var out []GuildCommandPermissions
	err := Do(ctx, "GET", commandPermissionsPath(appID, guildID)+"permissions", "Bot "+c.Token, nil, &out)
	return out, err
}

// GetCommandPermissions returns one command's overwrites in a guild. A command
// with no overwrites returns API error 10066.
func (c *Client) GetCommandPermissions(ctx context.Context, appID, guildID, commandID Snowflake) (*GuildCommandPermissions, error) {
	var out GuildCommandPermissions
	err := Do(ctx, "GET", commandPermissionsPath(appID, guildID)+commandID.String()+"/permissions", "Bot "+c.Token, nil, &out)
	return &out, err
}

// EditCommandPermissions replaces all of one command's overwrites in a guild.
// Discord rejects bot tokens here, so the client's token is not used: bearer
// must be an OAuth2 access token with the applications.commands.permissions.update
// scope, from a user who has Manage Guild and Manage Roles in the guild and
// can use the command.
func (c *Client) EditCommandPermissions(ctx context.Context, bearer string, appID, guildID, commandID Snowflake, perms []CommandPermission) (*GuildCommandPermissions, error) {
	body := struct {
		Permissions []CommandPermission `json:"permissions"`
	}{perms}
	var out GuildCommandPermissions
	err := Do(ctx, "PUT", commandPermissionsPath(appID, guildID)+commandID.String()+"/permissions", "Bearer "+bearer, body, &out)
	return &out, err
}
