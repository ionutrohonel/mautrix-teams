package teamsconnector

import (
	"context"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/rs/zerolog"
	"go.mau.fi/util/random"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/commands"
	"maunium.net/go/mautrix/bridgev2/networkid"
	"maunium.net/go/mautrix/bridgev2/simplevent"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"
)

type TeamsConnector struct {
	Bridge *bridgev2.Bridge
	Config Config
	Client *TeamsClient
	Graph  *Graph

	ServiceLogin *bridgev2.UserLogin
}

var _ bridgev2.NetworkConnector = (*TeamsConnector)(nil)
var _ bridgev2.StoppableNetwork = (*TeamsConnector)(nil)
var teamsGeneralCaps = &bridgev2.NetworkGeneralCapabilities{}

func (tc *TeamsConnector) GetName() bridgev2.BridgeName {
	return bridgev2.BridgeName{
		DisplayName:          "Microsoft Teams",
		NetworkURL:           "https://teams.microsoft.com",
		NetworkIcon:          "", // optional
		NetworkID:            "teams",
		BeeperBridgeType:     "teams",
		DefaultPort:          29800,
		DefaultCommandPrefix: "!teams",
	}
}

func (tc *TeamsConnector) Init(bridge *bridgev2.Bridge) {
	tc.Bridge = bridge
	// Register minimal admin command(s)
	if p, ok := bridge.Commands.(*commands.Processor); ok {
		p.AddHandlers(cmdTeamsInvite, cmdTeamsCreatePortal, cmdTeamsConnect, cmdTeamsDisconnect)
	}
	// Prepare client; actual HTTP/token init in Start
	tc.Client = &TeamsClient{Main: tc}
}

func (tc *TeamsConnector) Start(ctx context.Context) error {
	// Initialize Graph client
	if tc.Graph == nil {
		base := tc.Config.GraphBaseURL
		if base == "" {
			base = "https://graph.microsoft.com"
		}
		tc.Graph = NewGraph(tc.Config)
	}
	// Initialize client for future operations
	if tc.Client == nil {
		tc.Client = &TeamsClient{Main: tc}
	}
	// Log loaded network config for visibility
	zerolog.Ctx(ctx).Info().Str("default_chat_id", tc.Config.DefaultChatID).Str("service_user_mxid", tc.Config.ServiceUserMXID).Msg("Teams network config loaded")
	// Ensure service user login and create default portal
	if tc.Config.ServiceUserMXID != "" {
		// Expect a pre-created service login with ID "teams-service"
		login := tc.Bridge.GetCachedUserLoginByID(networkid.UserLoginID("teams-service"))
		if login != nil {
			if err := tc.LoadUserLogin(ctx, login); err != nil {
				return err
			}
			tc.ServiceLogin = login
			if tc.Config.DefaultChatID != "" {
				pk := MakePortalKey(tc.Config.DefaultChatID)
				pk.Receiver = login.ID
				zerolog.Ctx(ctx).Info().Str("portal_key", string(pk.ID)).Str("receiver", string(pk.Receiver)).Msg("Queueing portal creation for default Teams chat")
				login.QueueRemoteEvent(&simplevent.ChatResync{EventMeta: simplevent.EventMeta{Type: bridgev2.RemoteEventChatResync, PortalKey: pk, CreatePortal: true}})
			}
		} else {
			zerolog.Ctx(ctx).Debug().Msg("Service login 'teams-service' not in cache yet; will auto-create portal when login loads")
		}
	}
	return nil
}

func (tc *TeamsConnector) Stop() {
	// stop background loops if any
}

var cmdTeamsInvite = &commands.FullHandler{
	Func: fnTeamsInvite,
	Name: "invite",
	Help: commands.HelpMeta{
		Section:     commands.HelpSectionAdmin,
		Description: "Invite a Matrix user to the current Teams portal room (admin only).",
		Args:        "<_mxid_>",
	},
	RequiresPortal: true,
}

func fnTeamsInvite(ce *commands.Event) {
	if len(ce.Args) != 1 {
		ce.Reply("Usage: `$cmdprefix invite <mxid>`")
		return
	}
	if ce.Portal == nil || ce.Portal.MXID == "" {
		ce.Reply("This command must be used in a portal room")
		return
	}

	ce.Reply("Invite is supported via the homeserver client API. Please run the POST invite request with your AS token as previously instructed.")
}

var cmdTeamsCreatePortal = &commands.FullHandler{
	Func: fnTeamsCreatePortal,
	Name: "create-portal",
	Help: commands.HelpMeta{
		Section:     commands.HelpSectionAdmin,
		Description: "Create a Teams portal by chat ID (queues ChatResync with CreatePortal)",
		Args:        "<_teams_chat_id_>",
	},
}

func fnTeamsCreatePortal(ce *commands.Event) {
	if ce.Bridge == nil {
		ce.Reply("Internal error: bridge not available")
		return
	}
	if len(ce.Args) != 1 {
		ce.Reply("Usage: `$cmdprefix create-portal <teams_chat_id>`")
		return
	}
	chatID := ce.Args[0]
	login := ce.Bridge.GetCachedUserLoginByID(networkid.UserLoginID("teams-service"))
	if login == nil {
		ce.Reply("Service login 'teams-service' not found")
		return
	}
	pk := MakePortalKey(chatID)
	pk.Receiver = login.ID
	res := login.QueueRemoteEvent(&simplevent.ChatResync{EventMeta: simplevent.EventMeta{Type: bridgev2.RemoteEventChatResync, PortalKey: pk, CreatePortal: true, PostHandleFunc: func(ctx context.Context, portal *bridgev2.Portal) {
		if portal == nil || portal.MXID == "" {
			zerolog.Ctx(ctx).Warn().Msg("ChatResync PostHandle (manual): no portal created")
		} else {
			zerolog.Ctx(ctx).Info().Str("mxid", string(portal.MXID)).Msg("ChatResync PostHandle (manual): portal created")
		}
	}}})
	ce.Reply("Queued portal creation for %s (receiver=%s) success=%v", chatID, string(login.ID), res.Success)
}

var cmdTeamsConnect = &commands.FullHandler{
	Func: fnTeamsConnect,
	Name: "connect",
	Help: commands.HelpMeta{
		Section:     commands.HelpSectionPortalManagement,
		Description: "Connect this Matrix room to a Teams chat",
		Args:        "<_teams_chat_id_>",
	},
	RequiresPortal: true,
}

var cmdTeamsDisconnect = &commands.FullHandler{
	Func: fnTeamsDisconnect,
	Name: "disconnect",
	Help: commands.HelpMeta{
		Section:     commands.HelpSectionPortalManagement,
		Description: "Disconnect this Matrix room from Teams",
	},
	RequiresPortal: true,
}

func fnTeamsConnect(ce *commands.Event) {
	if len(ce.Args) != 1 {
		ce.Reply("Usage: `$cmdprefix connect <teams_chat_id>`")
		return
	}

	chatID := ce.Args[0]
	login := ce.Bridge.GetCachedUserLoginByID(networkid.UserLoginID("teams-service"))
	if login == nil {
		ce.Reply("Service login 'teams-service' not found")
		return
	}

	pk := MakePortalKey(chatID)
	pk.Receiver = login.ID
	res := login.QueueRemoteEvent(&simplevent.ChatResync{EventMeta: simplevent.EventMeta{Type: bridgev2.RemoteEventChatResync, PortalKey: pk, CreatePortal: true, PostHandleFunc: func(ctx context.Context, portal *bridgev2.Portal) {
		if portal == nil || portal.MXID == "" {
			zerolog.Ctx(ctx).Warn().Msg("ChatResync PostHandle (connect): no portal created")
		} else {
			zerolog.Ctx(ctx).Info().Str("mxid", string(portal.MXID)).Msg("ChatResync PostHandle (connect): portal created")
		}
	}}})
	if !res.Success {
		ce.Reply("Failed to queue portal creation")
		return
	}
	ce.Reply("Queued portal creation for %s (receiver=%s)", chatID, string(login.ID))
}

func fnTeamsDisconnect(ce *commands.Event) {
	if ce.Portal == nil {
		ce.Reply("This room is not connected to any Teams chat")
		return
	}
	ce.Portal.MXID = ""
	if err := ce.Portal.Save(ce.Ctx); err != nil {
		ce.Reply("Failed to disconnect: %v", err)
		return
	}
	ce.Reply("✅ Disconnected this Matrix room from Teams")
}

func (tc *TeamsConnector) GetCapabilities() *bridgev2.NetworkGeneralCapabilities {
	return teamsGeneralCaps
}
func (tc *TeamsConnector) GetBridgeInfoVersion() (info, caps int) { return 1, 1 }

func (tc *TeamsConnector) GenerateTransactionID(_ id.UserID, _ id.RoomID, _ event.Type) networkid.RawTransactionID {
	// Generate a random tx id similar to WA implementation
	return networkid.RawTransactionID("teams-" + strings.ToUpper(hex.EncodeToString(random.Bytes(9))))
}

func (tc *TeamsConnector) CreateLogin(_ context.Context, _ *bridgev2.User, _ string) (bridgev2.LoginProcess, error) {
	return nil, bridgev2.RespError{
		ErrCode:    "FI.MAU.TEAMS.LOGIN_NOT_SUPPORTED",
		Err:        "Teams connector (MVP) does not support per-user logins",
		StatusCode: http.StatusNotImplemented,
	}
}

func (tc *TeamsConnector) GetLoginFlows() []bridgev2.LoginFlow { return nil }
