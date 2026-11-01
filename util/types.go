// Wire types for the Discord API (v10): gateway payloads, core objects,
// interactions, and REST request bodies.
package util

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

const (
	APIVersion = 10
	APIBase    = "https://discord.com/api/v10"
	Gateway    = "wss://gateway.discord.gg/?v=10&encoding=json"
)

// ---------------------------------------------------------------------------
// Snowflakes and permission bitsets (both sent as JSON strings)
// ---------------------------------------------------------------------------

func quoteUint(v uint64) []byte {
	return []byte(strconv.Quote(strconv.FormatUint(v, 10)))
}

func parseUint(b []byte) (uint64, error) {
	s := string(b)
	if s == "null" || s == `""` {
		return 0, nil
	}
	if unq, err := strconv.Unquote(s); err == nil {
		s = unq
	}
	return strconv.ParseUint(s, 10, 64)
}

// Snowflake is a Discord ID.
type Snowflake uint64

const discordEpochMs = 1420070400000

func (s Snowflake) String() string { return strconv.FormatUint(uint64(s), 10) }

// Time returns when the ID was created.
func (s Snowflake) Time() time.Time {
	return time.UnixMilli(int64(s>>22) + discordEpochMs)
}

func (s Snowflake) MarshalJSON() ([]byte, error) { return quoteUint(uint64(s)), nil }

func (s *Snowflake) UnmarshalJSON(b []byte) error {
	v, err := parseUint(b)
	*s = Snowflake(v)
	return err
}

// Permissions is a permission bitset.
type Permissions uint64

const (
	PermKickMembers        Permissions = 1 << 1
	PermBanMembers         Permissions = 1 << 2
	PermAdministrator      Permissions = 1 << 3
	PermManageChannels     Permissions = 1 << 4
	PermManageGuild        Permissions = 1 << 5
	PermViewChannel        Permissions = 1 << 10
	PermSendMessages       Permissions = 1 << 11
	PermManageMessages     Permissions = 1 << 13
	PermEmbedLinks         Permissions = 1 << 14
	PermAttachFiles        Permissions = 1 << 15
	PermReadMessageHistory Permissions = 1 << 16
	PermMentionEveryone    Permissions = 1 << 17
	PermManageRoles        Permissions = 1 << 28
	PermUseAppCommands     Permissions = 1 << 31
	PermModerateMembers    Permissions = 1 << 40
)

// Has reports whether every bit in p2 is set (Administrator grants all).
func (p Permissions) Has(p2 Permissions) bool {
	return p&PermAdministrator != 0 || p&p2 == p2
}

func (p Permissions) MarshalJSON() ([]byte, error) { return quoteUint(uint64(p)), nil }

func (p *Permissions) UnmarshalJSON(b []byte) error {
	v, err := parseUint(b)
	*p = Permissions(v)
	return err
}

// ---------------------------------------------------------------------------
// Gateway
// ---------------------------------------------------------------------------

type Opcode int

const (
	OpDispatch            Opcode = 0
	OpHeartbeat           Opcode = 1
	OpIdentify            Opcode = 2
	OpPresenceUpdate      Opcode = 3
	OpVoiceStateUpdate    Opcode = 4
	OpResume              Opcode = 6
	OpReconnect           Opcode = 7
	OpRequestGuildMembers Opcode = 8
	OpInvalidSession      Opcode = 9
	OpHello               Opcode = 10
	OpHeartbeatACK        Opcode = 11
	OpClose               Opcode = 1000
)

// GatewayPayload is the envelope for every gateway message. D has no
// omitzero because heartbeats must send "d": null before the first dispatch.
type GatewayPayload struct {
	Op Opcode          `json:"op"`
	D  json.RawMessage `json:"d"`
	S  *int64          `json:"s,omitzero"`
	T  string          `json:"t,omitzero"`
}

type Intents uint64

const (
	IntentGuilds                      Intents = 1 << 0
	IntentGuildMembers                Intents = 1 << 1 // privileged
	IntentGuildModeration             Intents = 1 << 2
	IntentGuildExpressions            Intents = 1 << 3
	IntentGuildIntegrations           Intents = 1 << 4
	IntentGuildWebhooks               Intents = 1 << 5
	IntentGuildInvites                Intents = 1 << 6
	IntentGuildVoiceStates            Intents = 1 << 7
	IntentGuildPresences              Intents = 1 << 8 // privileged
	IntentGuildMessages               Intents = 1 << 9
	IntentGuildMessageReactions       Intents = 1 << 10
	IntentGuildMessageTyping          Intents = 1 << 11
	IntentDirectMessages              Intents = 1 << 12
	IntentDirectMessageReactions      Intents = 1 << 13
	IntentDirectMessageTyping         Intents = 1 << 14
	IntentMessageContent              Intents = 1 << 15 // privileged
	IntentGuildScheduledEvents        Intents = 1 << 16
	IntentAutoModerationConfiguration Intents = 1 << 20
	IntentAutoModerationExecution     Intents = 1 << 21
	IntentGuildMessagePolls           Intents = 1 << 24
	IntentDirectMessagePolls          Intents = 1 << 25
)

// Gateway close codes.
const (
	CloseUnknownError         = 4000
	CloseUnknownOpcode        = 4001
	CloseDecodeError          = 4002
	CloseNotAuthenticated     = 4003
	CloseAuthenticationFailed = 4004
	CloseAlreadyAuthenticated = 4005
	CloseInvalidSeq           = 4007
	CloseRateLimited          = 4008
	CloseSessionTimedOut      = 4009
	CloseInvalidShard         = 4010
	CloseShardingRequired     = 4011
	CloseInvalidAPIVersion    = 4012
	CloseInvalidIntents       = 4013
	CloseDisallowedIntents    = 4014
)

// CanReconnect reports whether reconnecting after this close code makes sense.
func CanReconnect(code int) bool {
	switch code {
	case CloseAuthenticationFailed, CloseInvalidShard, CloseShardingRequired,
		CloseInvalidAPIVersion, CloseInvalidIntents, CloseDisallowedIntents:
		return false
	}
	return true
}

// Dispatch event names (GatewayPayload.T).
const (
	EventReady             = "READY"
	EventResumed           = "RESUMED"
	EventGuildCreate       = "GUILD_CREATE"
	EventGuildUpdate       = "GUILD_UPDATE"
	EventGuildDelete       = "GUILD_DELETE"
	EventGuildMemberAdd    = "GUILD_MEMBER_ADD"
	EventGuildMemberRemove = "GUILD_MEMBER_REMOVE"
	EventGuildMemberUpdate = "GUILD_MEMBER_UPDATE"
	EventChannelCreate     = "CHANNEL_CREATE"
	EventChannelUpdate     = "CHANNEL_UPDATE"
	EventChannelDelete     = "CHANNEL_DELETE"
	EventMessageCreate     = "MESSAGE_CREATE"
	EventMessageUpdate     = "MESSAGE_UPDATE"
	EventMessageDelete     = "MESSAGE_DELETE"
	EventInteractionCreate = "INTERACTION_CREATE"

	// Sent without any intent; D is a GuildCommandPermissions.
	EventApplicationCommandPermissionsUpdate = "APPLICATION_COMMAND_PERMISSIONS_UPDATE"
)

type Hello struct {
	HeartbeatInterval int      `json:"heartbeat_interval"` // milliseconds
	Trace             []string `json:"_trace,omitzero"`
}

type IdentifyProperties struct {
	OS      string `json:"os"`
	Browser string `json:"browser"`
	Device  string `json:"device"`
}

type Identify struct {
	Token          string             `json:"token"`
	Intents        Intents            `json:"intents"`
	Properties     IdentifyProperties `json:"properties"`
	Compress       bool               `json:"compress,omitzero"`
	LargeThreshold int                `json:"large_threshold,omitzero"`
	Shard          *[2]int            `json:"shard,omitzero"`
	Presence       *PresenceUpdate    `json:"presence,omitzero"`
}

type Resume struct {
	Token     string `json:"token"`
	SessionID string `json:"session_id"`
	Seq       int64  `json:"seq"`
}

type Ready struct {
	V                int                `json:"v"`
	User             User               `json:"user"`
	Guilds           []UnavailableGuild `json:"guilds"`
	SessionID        string             `json:"session_id"`
	ResumeGatewayURL string             `json:"resume_gateway_url"`
	Shard            *[2]int            `json:"shard,omitzero"`
	Application      struct {
		ID    Snowflake `json:"id"`
		Flags int       `json:"flags"`
	} `json:"application"`
}

type ActivityType int

const (
	ActivityPlaying   ActivityType = 0
	ActivityStreaming ActivityType = 1
	ActivityListening ActivityType = 2
	ActivityWatching  ActivityType = 3
	ActivityCustom    ActivityType = 4
	ActivityCompeting ActivityType = 5
)

type Activity struct {
	Name  string       `json:"name"`
	Type  ActivityType `json:"type"`
	URL   string       `json:"url,omitzero"`
	State string       `json:"state,omitzero"` // text for ActivityCustom
}

type PresenceUpdate struct {
	Since      *int64     `json:"since"` // unix ms when idle, or nil
	Activities []Activity `json:"activities"`
	Status     string     `json:"status"` // online, dnd, idle, invisible
	AFK        bool       `json:"afk"`
}

// ---------------------------------------------------------------------------
// Core objects
// ---------------------------------------------------------------------------

type User struct {
	ID            Snowflake `json:"id"`
	Username      string    `json:"username"`
	Discriminator string    `json:"discriminator"`
	GlobalName    *string   `json:"global_name"`
	Avatar        *string   `json:"avatar"`
	Bot           bool      `json:"bot,omitzero"`
	System        bool      `json:"system,omitzero"`
}

// Mention returns the <@id> mention string.
func (u User) Mention() string { return "<@" + u.ID.String() + ">" }

// DisplayName prefers the global display name over the username.
func (u User) DisplayName() string {
	if u.GlobalName != nil && *u.GlobalName != "" {
		return *u.GlobalName
	}
	return u.Username
}

type Member struct {
	User                       *User        `json:"user,omitzero"`
	Nick                       *string      `json:"nick,omitzero"`
	Avatar                     *string      `json:"avatar,omitzero"`
	Roles                      []Snowflake  `json:"roles"`
	JoinedAt                   time.Time    `json:"joined_at"`
	Deaf                       bool         `json:"deaf"`
	Mute                       bool         `json:"mute"`
	Pending                    bool         `json:"pending,omitzero"`
	CommunicationDisabledUntil *time.Time   `json:"communication_disabled_until,omitzero"`
	Permissions                *Permissions `json:"permissions,omitzero"` // only in interactions
}

type Role struct {
	ID          Snowflake   `json:"id"`
	Name        string      `json:"name"`
	Color       int         `json:"color"`
	Hoist       bool        `json:"hoist"`
	Position    int         `json:"position"`
	Permissions Permissions `json:"permissions"`
	Managed     bool        `json:"managed"`
	Mentionable bool        `json:"mentionable"`
}

type UnavailableGuild struct {
	ID          Snowflake `json:"id"`
	Unavailable bool      `json:"unavailable"`
}

type Guild struct {
	ID          Snowflake `json:"id"`
	Name        string    `json:"name"`
	Icon        *string   `json:"icon"`
	OwnerID     Snowflake `json:"owner_id"`
	Roles       []Role    `json:"roles"`
	Unavailable bool      `json:"unavailable,omitzero"`

	// Only present in GUILD_CREATE.
	MemberCount int       `json:"member_count,omitzero"`
	Members     []Member  `json:"members,omitzero"`
	Channels    []Channel `json:"channels,omitzero"`
	Threads     []Channel `json:"threads,omitzero"`
}

type ChannelType int

const (
	ChannelGuildText          ChannelType = 0
	ChannelDM                 ChannelType = 1
	ChannelGuildVoice         ChannelType = 2
	ChannelGroupDM            ChannelType = 3
	ChannelGuildCategory      ChannelType = 4
	ChannelGuildAnnouncement  ChannelType = 5
	ChannelAnnouncementThread ChannelType = 10
	ChannelPublicThread       ChannelType = 11
	ChannelPrivateThread      ChannelType = 12
	ChannelGuildStageVoice    ChannelType = 13
	ChannelGuildDirectory     ChannelType = 14
	ChannelGuildForum         ChannelType = 15
	ChannelGuildMedia         ChannelType = 16
)

type Channel struct {
	ID            Snowflake   `json:"id"`
	Type          ChannelType `json:"type"`
	GuildID       Snowflake   `json:"guild_id,omitzero"`
	Name          string      `json:"name,omitzero"`
	Topic         *string     `json:"topic,omitzero"`
	Position      int         `json:"position,omitzero"`
	ParentID      *Snowflake  `json:"parent_id,omitzero"`
	NSFW          bool        `json:"nsfw,omitzero"`
	LastMessageID *Snowflake  `json:"last_message_id,omitzero"`
	OwnerID       Snowflake   `json:"owner_id,omitzero"` // threads
	Recipients    []User      `json:"recipients,omitzero"`
}

// ---------------------------------------------------------------------------
// Messages
// ---------------------------------------------------------------------------

type MessageType int

const (
	MessageDefault          MessageType = 0
	MessageGuildMemberJoin  MessageType = 7
	MessageReply            MessageType = 19
	MessageChatInputCommand MessageType = 20
)

type MessageFlags int

const (
	MessageFlagSuppressEmbeds        MessageFlags = 1 << 2
	MessageFlagEphemeral             MessageFlags = 1 << 6
	MessageFlagSuppressNotifications MessageFlags = 1 << 12
	MessageFlagIsComponentsV2        MessageFlags = 1 << 15 // no content or embeds; can't be unset once sent
)

type Message struct {
	ID               Snowflake         `json:"id"`
	ChannelID        Snowflake         `json:"channel_id"`
	GuildID          Snowflake         `json:"guild_id,omitzero"` // gateway only
	Author           User              `json:"author"`
	Member           *Member           `json:"member,omitzero"` // gateway only, no User
	Content          string            `json:"content"`         // needs MESSAGE_CONTENT intent
	Timestamp        time.Time         `json:"timestamp"`
	EditedTimestamp  *time.Time        `json:"edited_timestamp"`
	TTS              bool              `json:"tts"`
	MentionEveryone  bool              `json:"mention_everyone"`
	Mentions         []User            `json:"mentions"`
	MentionRoles     []Snowflake       `json:"mention_roles"`
	Attachments      []Attachment      `json:"attachments"`
	Embeds           []Embed           `json:"embeds"`
	Pinned           bool              `json:"pinned"`
	WebhookID        Snowflake         `json:"webhook_id,omitzero"`
	Type             MessageType       `json:"type"`
	Flags            MessageFlags      `json:"flags,omitzero"`
	MessageReference *MessageReference `json:"message_reference,omitzero"`
	Components       []Component       `json:"components,omitzero"`
}

type MessageReference struct {
	MessageID       Snowflake `json:"message_id,omitzero"`
	ChannelID       Snowflake `json:"channel_id,omitzero"`
	GuildID         Snowflake `json:"guild_id,omitzero"`
	FailIfNotExists *bool     `json:"fail_if_not_exists,omitzero"`
}

type MessageDelete struct {
	ID        Snowflake `json:"id"`
	ChannelID Snowflake `json:"channel_id"`
	GuildID   Snowflake `json:"guild_id,omitzero"`
}

type Attachment struct {
	ID          Snowflake `json:"id"`
	Filename    string    `json:"filename"`
	Size        int       `json:"size"`
	URL         string    `json:"url"`
	ProxyURL    string    `json:"proxy_url"`
	ContentType string    `json:"content_type,omitzero"`
	Width       *int      `json:"width,omitzero"`
	Height      *int      `json:"height,omitzero"`
}

type Embed struct {
	Title       string       `json:"title,omitzero"`
	Type        string       `json:"type,omitzero"`
	Description string       `json:"description,omitzero"`
	URL         string       `json:"url,omitzero"`
	Timestamp   *time.Time   `json:"timestamp,omitzero"`
	Color       int          `json:"color,omitzero"`
	Footer      *EmbedFooter `json:"footer,omitzero"`
	Image       *EmbedMedia  `json:"image,omitzero"`
	Thumbnail   *EmbedMedia  `json:"thumbnail,omitzero"`
	Author      *EmbedAuthor `json:"author,omitzero"`
	Fields      []EmbedField `json:"fields,omitzero"`
}

type EmbedFooter struct {
	Text    string `json:"text"`
	IconURL string `json:"icon_url,omitzero"`
}

type EmbedMedia struct {
	URL    string `json:"url"`
	Width  int    `json:"width,omitzero"`
	Height int    `json:"height,omitzero"`
}

type EmbedAuthor struct {
	Name    string `json:"name"`
	URL     string `json:"url,omitzero"`
	IconURL string `json:"icon_url,omitzero"`
}

type EmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitzero"`
}

// AllowedMentions controls who a message can ping. Set Parse to []string{}
// (not nil) to suppress every mention.
type AllowedMentions struct {
	Parse       []string    `json:"parse"` // "roles", "users", "everyone"
	Roles       []Snowflake `json:"roles,omitzero"`
	Users       []Snowflake `json:"users,omitzero"`
	RepliedUser bool        `json:"replied_user,omitzero"`
}

// MessageCreate is the body for POST /channels/{id}/messages.
type MessageCreate struct {
	Content          string            `json:"content,omitzero"`
	TTS              bool              `json:"tts,omitzero"`
	Embeds           []Embed           `json:"embeds,omitzero"`
	AllowedMentions  *AllowedMentions  `json:"allowed_mentions,omitzero"`
	MessageReference *MessageReference `json:"message_reference,omitzero"`
	Components       []Component       `json:"components,omitzero"`
	Flags            MessageFlags      `json:"flags,omitzero"`
}

// MessageEdit is the body for PATCH /channels/{id}/messages/{id}. Unset
// fields are left as they are. To clear one, set Content to new("") or a
// slice to an empty non-nil slice, like []Embed{}.
type MessageEdit struct {
	Content         *string          `json:"content,omitzero"`
	Embeds          []Embed          `json:"embeds,omitzero"`
	AllowedMentions *AllowedMentions `json:"allowed_mentions,omitzero"`
	Components      []Component      `json:"components,omitzero"`
	Flags           *MessageFlags    `json:"flags,omitzero"` // only SuppressEmbeds can change
}

// ---------------------------------------------------------------------------
// Components
// ---------------------------------------------------------------------------

type ComponentType int

const (
	ComponentActionRow         ComponentType = 1
	ComponentButton            ComponentType = 2
	ComponentStringSelect      ComponentType = 3
	ComponentTextInput         ComponentType = 4
	ComponentUserSelect        ComponentType = 5
	ComponentRoleSelect        ComponentType = 6
	ComponentMentionableSelect ComponentType = 7
	ComponentChannelSelect     ComponentType = 8
	ComponentTextDisplay       ComponentType = 10 // components v2
	ComponentSeparator         ComponentType = 14 // components v2
	ComponentContainer         ComponentType = 17 // components v2
)

type SeparatorSpacing int

const (
	SeparatorSmall SeparatorSpacing = 1
	SeparatorLarge SeparatorSpacing = 2
)

type ButtonStyle int

const (
	ButtonPrimary   ButtonStyle = 1
	ButtonSecondary ButtonStyle = 2
	ButtonSuccess   ButtonStyle = 3
	ButtonDanger    ButtonStyle = 4
	ButtonLink      ButtonStyle = 5
)

// Component is a flat union of the common component fields; set the ones
// that apply to Type. Action rows and containers hold children in Components.
// Components v2 types need MessageFlagIsComponentsV2 on the message.
type Component struct {
	Type        ComponentType  `json:"type"`
	CustomID    string         `json:"custom_id,omitzero"`
	Style       int            `json:"style,omitzero"` // ButtonStyle, or 1/2 for text inputs
	Label       string         `json:"label,omitzero"`
	URL         string         `json:"url,omitzero"`
	Disabled    bool           `json:"disabled,omitzero"`
	Placeholder string         `json:"placeholder,omitzero"`
	Options     []SelectOption `json:"options,omitzero"`
	MinValues   *int           `json:"min_values,omitzero"`
	MaxValues   *int           `json:"max_values,omitzero"`
	Required    *bool          `json:"required,omitzero"`
	Value       string         `json:"value,omitzero"`
	Components  []Component    `json:"components,omitzero"`

	Content     string           `json:"content,omitzero"`      // text display, markdown
	AccentColor *int             `json:"accent_color,omitzero"` // container; nil for no bar
	Spoiler     bool             `json:"spoiler,omitzero"`      // container
	Divider     *bool            `json:"divider,omitzero"`      // separator; defaults to true
	Spacing     SeparatorSpacing `json:"spacing,omitzero"`      // separator; defaults to small
}

type SelectOption struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Description string `json:"description,omitzero"`
	Default     bool   `json:"default,omitzero"`
}

// ---------------------------------------------------------------------------
// Application commands
// ---------------------------------------------------------------------------

type ApplicationCommandType int

const (
	CommandChatInput         ApplicationCommandType = 1
	CommandUser              ApplicationCommandType = 2
	CommandMessage           ApplicationCommandType = 3
	CommandPrimaryEntryPoint ApplicationCommandType = 4 // Activities only
)

// IntegrationType is where an app is installed.
type IntegrationType int

const (
	IntegrationGuildInstall IntegrationType = 0
	IntegrationUserInstall  IntegrationType = 1
)

// InteractionContextType is where a command can be used.
type InteractionContextType int

const (
	ContextGuild          InteractionContextType = 0
	ContextBotDM          InteractionContextType = 1
	ContextPrivateChannel InteractionContextType = 2 // group DMs and other users' DMs; user installs only
)

type OptionType int

const (
	OptionSubCommand      OptionType = 1
	OptionSubCommandGroup OptionType = 2
	OptionString          OptionType = 3
	OptionInteger         OptionType = 4
	OptionBoolean         OptionType = 5
	OptionUser            OptionType = 6
	OptionChannel         OptionType = 7
	OptionRole            OptionType = 8
	OptionMentionable     OptionType = 9
	OptionNumber          OptionType = 10
	OptionAttachment      OptionType = 11
)

// ApplicationCommand is used both to register commands and as returned by the API.
//
// Access is decided in layers:
//   - Contexts and IntegrationTypes pick where the command exists at all.
//     Both are ignored for guild commands.
//   - DefaultMemberPermissions hides it from members missing those permissions.
//     nil means everyone; new(Permissions(0)) means administrators only.
//   - Guild admins can then allow or deny specific roles, users, and channels
//     (see CommandPermission). Those overwrites replace the default.
type ApplicationCommand struct {
	ID                       Snowflake                `json:"id,omitzero"`
	Type                     ApplicationCommandType   `json:"type,omitzero"`
	ApplicationID            Snowflake                `json:"application_id,omitzero"`
	GuildID                  Snowflake                `json:"guild_id,omitzero"` // guild commands
	Name                     string                   `json:"name"`
	NameLocalizations        map[string]string        `json:"name_localizations,omitzero"`
	Description              string                   `json:"description"` // empty for user/message commands
	DescriptionLocalizations map[string]string        `json:"description_localizations,omitzero"`
	Options                  []CommandOption          `json:"options,omitzero"`
	DefaultMemberPermissions *Permissions             `json:"default_member_permissions,omitzero"`
	NSFW                     bool                     `json:"nsfw,omitzero"`
	IntegrationTypes         []IntegrationType        `json:"integration_types,omitzero"` // default: guild install
	Contexts                 []InteractionContextType `json:"contexts,omitzero"`
	Version                  Snowflake                `json:"version,omitzero"`
}

type CommandOption struct {
	Type         OptionType      `json:"type"`
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	Required     bool            `json:"required,omitzero"`
	Choices      []CommandChoice `json:"choices,omitzero"`
	Options      []CommandOption `json:"options,omitzero"`
	ChannelTypes []ChannelType   `json:"channel_types,omitzero"`
	MinValue     *float64        `json:"min_value,omitzero"`
	MaxValue     *float64        `json:"max_value,omitzero"`
	MinLength    *int            `json:"min_length,omitzero"`
	MaxLength    *int            `json:"max_length,omitzero"`
	Autocomplete bool            `json:"autocomplete,omitzero"`
}

type CommandChoice struct {
	Name  string `json:"name"`
	Value any    `json:"value"` // string, int, or float64
}

// ---------------------------------------------------------------------------
// Application command permissions
// ---------------------------------------------------------------------------

type CommandPermissionType int

const (
	CommandPermissionRole    CommandPermissionType = 1
	CommandPermissionUser    CommandPermissionType = 2
	CommandPermissionChannel CommandPermissionType = 3
)

// EveryoneID is the overwrite ID for @everyone (a role overwrite).
func EveryoneID(guildID Snowflake) Snowflake { return guildID }

// AllChannelsID is the overwrite ID for every channel in a guild.
func AllChannelsID(guildID Snowflake) Snowflake { return guildID - 1 }

// CommandPermission allows or denies a command for one role, user, or channel.
// Channel overwrites also cover threads in that channel.
type CommandPermission struct {
	ID         Snowflake             `json:"id"`
	Type       CommandPermissionType `json:"type"`
	Permission bool                  `json:"permission"` // true allows, false denies
}

// GuildCommandPermissions holds a guild's overwrites for one command.
type GuildCommandPermissions struct {
	ID            Snowflake           `json:"id"` // command ID, or the app ID (see AppWide)
	ApplicationID Snowflake           `json:"application_id"`
	GuildID       Snowflake           `json:"guild_id"`
	Permissions   []CommandPermission `json:"permissions"` // max 100
}

// AppWide reports whether these overwrites apply to every command in the
// guild that has no overwrites of its own.
func (g GuildCommandPermissions) AppWide() bool { return g.ID == g.ApplicationID }

// ---------------------------------------------------------------------------
// Interactions
// ---------------------------------------------------------------------------

type InteractionType int

const (
	InteractionPing               InteractionType = 1
	InteractionApplicationCommand InteractionType = 2
	InteractionMessageComponent   InteractionType = 3
	InteractionAutocomplete       InteractionType = 4
	InteractionModalSubmit        InteractionType = 5
)

type Interaction struct {
	ID             Snowflake       `json:"id"`
	ApplicationID  Snowflake       `json:"application_id"`
	Type           InteractionType `json:"type"`
	Data           json.RawMessage `json:"data,omitzero"` // decode with the helpers below
	GuildID        Snowflake       `json:"guild_id,omitzero"`
	ChannelID      Snowflake       `json:"channel_id,omitzero"`
	Member         *Member         `json:"member,omitzero"` // set in guilds
	User           *User           `json:"user,omitzero"`   // set in DMs
	Token          string          `json:"token"`
	Version        int             `json:"version"`
	Message        *Message        `json:"message,omitzero"` // component interactions
	AppPermissions Permissions     `json:"app_permissions"`
	Locale         string          `json:"locale,omitzero"`
	GuildLocale    string          `json:"guild_locale,omitzero"`

	Context *InteractionContextType `json:"context,omitzero"`
	// Which installs allowed this interaction: guild install maps to the guild
	// ID (0 in a bot DM), user install maps to the user's ID.
	AuthorizingIntegrationOwners map[IntegrationType]Snowflake `json:"authorizing_integration_owners,omitzero"`
}

// Invoker returns the user who triggered the interaction, in a guild or DM.
func (i *Interaction) Invoker() *User {
	if i.Member != nil && i.Member.User != nil {
		return i.Member.User
	}
	return i.User
}

// CommandData decodes Data for application command and autocomplete interactions.
func (i *Interaction) CommandData() (*CommandInteractionData, error) {
	if i.Type != InteractionApplicationCommand && i.Type != InteractionAutocomplete {
		return nil, fmt.Errorf("discord: interaction type %d has no command data", i.Type)
	}
	var d CommandInteractionData
	return &d, json.Unmarshal(i.Data, &d)
}

// ComponentData decodes Data for message component interactions.
func (i *Interaction) ComponentData() (*ComponentInteractionData, error) {
	if i.Type != InteractionMessageComponent {
		return nil, fmt.Errorf("discord: interaction type %d has no component data", i.Type)
	}
	var d ComponentInteractionData
	return &d, json.Unmarshal(i.Data, &d)
}

// ModalData decodes Data for modal submit interactions.
func (i *Interaction) ModalData() (*ModalSubmitData, error) {
	if i.Type != InteractionModalSubmit {
		return nil, fmt.Errorf("discord: interaction type %d has no modal data", i.Type)
	}
	var d ModalSubmitData
	return &d, json.Unmarshal(i.Data, &d)
}

type CommandInteractionData struct {
	ID       Snowflake                  `json:"id"`
	Name     string                     `json:"name"`
	Type     ApplicationCommandType     `json:"type"`
	Resolved *ResolvedData              `json:"resolved,omitzero"`
	Options  []CommandInteractionOption `json:"options,omitzero"`
	GuildID  Snowflake                  `json:"guild_id,omitzero"`
	TargetID Snowflake                  `json:"target_id,omitzero"` // user/message commands
}

// Option finds a top-level option by name.
func (d *CommandInteractionData) Option(name string) (*CommandInteractionOption, bool) {
	for i := range d.Options {
		if d.Options[i].Name == name {
			return &d.Options[i], true
		}
	}
	return nil, false
}

type CommandInteractionOption struct {
	Name    string                     `json:"name"`
	Type    OptionType                 `json:"type"`
	Value   json.RawMessage            `json:"value,omitzero"`
	Options []CommandInteractionOption `json:"options,omitzero"` // subcommands
	Focused bool                       `json:"focused,omitzero"` // autocomplete
}

func (o *CommandInteractionOption) String() (s string, err error) {
	return s, json.Unmarshal(o.Value, &s)
}

func (o *CommandInteractionOption) Int() (n int64, err error) {
	return n, json.Unmarshal(o.Value, &n)
}

func (o *CommandInteractionOption) Float() (f float64, err error) {
	return f, json.Unmarshal(o.Value, &f)
}

func (o *CommandInteractionOption) Bool() (b bool, err error) {
	return b, json.Unmarshal(o.Value, &b)
}

// Snowflake reads user, channel, role, mentionable, and attachment options.
func (o *CommandInteractionOption) Snowflake() (id Snowflake, err error) {
	return id, json.Unmarshal(o.Value, &id)
}

// ResolvedData holds the full objects behind ID-typed options.
type ResolvedData struct {
	Users       map[Snowflake]User       `json:"users,omitzero"`
	Members     map[Snowflake]Member     `json:"members,omitzero"` // partial, no User
	Roles       map[Snowflake]Role       `json:"roles,omitzero"`
	Channels    map[Snowflake]Channel    `json:"channels,omitzero"`
	Messages    map[Snowflake]Message    `json:"messages,omitzero"`
	Attachments map[Snowflake]Attachment `json:"attachments,omitzero"`
}

type ComponentInteractionData struct {
	CustomID      string        `json:"custom_id"`
	ComponentType ComponentType `json:"component_type"`
	Values        []string      `json:"values,omitzero"` // select menus
	Resolved      *ResolvedData `json:"resolved,omitzero"`
}

type ModalSubmitData struct {
	CustomID   string      `json:"custom_id"`
	Components []Component `json:"components"` // action rows of text inputs
}

type InteractionResponseType int

const (
	ResponsePong                             InteractionResponseType = 1
	ResponseChannelMessageWithSource         InteractionResponseType = 4
	ResponseDeferredChannelMessageWithSource InteractionResponseType = 5
	ResponseDeferredUpdateMessage            InteractionResponseType = 6
	ResponseUpdateMessage                    InteractionResponseType = 7
	ResponseAutocompleteResult               InteractionResponseType = 8
	ResponseModal                            InteractionResponseType = 9
)

// InteractionResponse is the body for POST /interactions/{id}/{token}/callback.
type InteractionResponse struct {
	Type InteractionResponseType  `json:"type"`
	Data *InteractionCallbackData `json:"data,omitzero"`
}

type InteractionCallbackData struct {
	TTS             bool             `json:"tts,omitzero"`
	Content         string           `json:"content,omitzero"`
	Embeds          []Embed          `json:"embeds,omitzero"`
	AllowedMentions *AllowedMentions `json:"allowed_mentions,omitzero"`
	Flags           MessageFlags     `json:"flags,omitzero"`
	Components      []Component      `json:"components,omitzero"`
	Choices         []CommandChoice  `json:"choices,omitzero"`   // autocomplete
	CustomID        string           `json:"custom_id,omitzero"` // modal
	Title           string           `json:"title,omitzero"`     // modal
}

// InteractionCallbackResponse is what the callback endpoint returns when
// called with ?with_response=true.
type InteractionCallbackResponse struct {
	Interaction InteractionCallback          `json:"interaction"`
	Resource    *InteractionCallbackResource `json:"resource,omitzero"`
}

type InteractionCallback struct {
	ID                       Snowflake       `json:"id"`
	Type                     InteractionType `json:"type"`
	ResponseMessageID        Snowflake       `json:"response_message_id,omitzero"`
	ResponseMessageLoading   bool            `json:"response_message_loading,omitzero"`
	ResponseMessageEphemeral bool            `json:"response_message_ephemeral,omitzero"`
}

type InteractionCallbackResource struct {
	Type    InteractionResponseType `json:"type"`
	Message *Message                `json:"message,omitzero"` // ChannelMessageWithSource and UpdateMessage only
}

// ---------------------------------------------------------------------------
// REST errors
// ---------------------------------------------------------------------------

// APIError is the JSON body Discord returns on 4xx responses.
type APIError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Errors  json.RawMessage `json:"errors,omitzero"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("discord: API error %d: %s", e.Code, e.Message)
}

// RateLimit is the body of a 429 response.
type RateLimit struct {
	Message    string  `json:"message"`
	RetryAfter float64 `json:"retry_after"` // seconds
	Global     bool    `json:"global"`
	Code       int     `json:"code,omitzero"`
}
