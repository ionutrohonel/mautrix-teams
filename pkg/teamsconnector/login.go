package teamsconnector

import (
	"context"

	"go.mau.fi/util/ptr"
	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/database"
	"maunium.net/go/mautrix/bridgev2/networkid"
	"maunium.net/go/mautrix/bridgev2/simplevent"
	"maunium.net/go/mautrix/event"
)

// Attach TeamsUserClient to any user login that should be able to send via Teams.
func (tc *TeamsConnector) LoadUserLogin(ctx context.Context, login *bridgev2.UserLogin) error {
	// Attach our Teams client as the NetworkAPI for this login
	login.Client = &TeamsUserClient{Main: tc, UserLogin: login}
	// For the service login, queue portal creation for the default chat
	if login.ID == networkid.UserLoginID("teams-service") {
		if tc.Config.DefaultChatID == "" {
			tc.Bridge.Log.Debug().Msg("No default_chat_id configured; will not auto-create portal on login")
		} else {
			pk := MakePortalKey(tc.Config.DefaultChatID)
			pk.Receiver = login.ID
			tc.Bridge.Log.Info().Str("portal_key", string(pk.ID)).Str("receiver", string(pk.Receiver)).Msg("Queuing portal creation for default Teams chat (on login)")
			// Provide GetChatInfoFunc and PostHandleFunc so we can observe processing
			res := login.QueueRemoteEvent(&simplevent.ChatResync{
				EventMeta: simplevent.EventMeta{
					Type:         bridgev2.RemoteEventChatResync,
					PortalKey:    pk,
					CreatePortal: true,
					PostHandleFunc: func(ctx context.Context, portal *bridgev2.Portal) {
						if portal == nil || portal.MXID == "" {
							tc.Bridge.Log.Warn().Msg("ChatResync PostHandle: no portal created")
						} else {
							tc.Bridge.Log.Info().Str("mxid", string(portal.MXID)).Msg("ChatResync PostHandle: portal created")
						}
					},
				},
				GetChatInfoFunc: login.Client.(*TeamsUserClient).GetChatInfo,
			})
			if !res.Success {
				tc.Bridge.Log.Warn().Msg("QueueRemoteEvent returned !Success for ChatResync")
			}
		}
	}
	return nil
}

type TeamsUserClient struct {
	Main      *TeamsConnector
	UserLogin *bridgev2.UserLogin
}

var _ bridgev2.ChatViewingNetworkAPI = (*TeamsUserClient)(nil)
var _ bridgev2.NetworkAPI = (*TeamsUserClient)(nil)

func (c *TeamsUserClient) IsLoggedIn() bool            { return true }
func (c *TeamsUserClient) Connect(ctx context.Context) {}
func (c *TeamsUserClient) Disconnect()                 {}
func (c *TeamsUserClient) HandleMatrixViewingChat(ctx context.Context, view *bridgev2.MatrixViewingChat) error {
	c.Main.Bridge.Log.Info().Msg("HandleMatrixViewingChat called (Teams)")
	return nil
}
func (c *TeamsUserClient) IsThisUser(ctx context.Context, uid networkid.UserID) bool { return false }

// Minimal capabilities: default empty features
func (c *TeamsUserClient) GetCapabilities(ctx context.Context, portal *bridgev2.Portal) *event.RoomFeatures {
	return &event.RoomFeatures{}
}

// Minimal chat info used to create the portal for the default chat
func (c *TeamsUserClient) GetChatInfo(ctx context.Context, portal *bridgev2.Portal) (*bridgev2.ChatInfo, error) {
	c.Main.Bridge.Log.Info().Str("portal_id", string(portal.ID)).Msg("GetChatInfo called for Teams portal creation")
	name := "Microsoft Teams Chat"
	topic := "Bridged Microsoft Teams chat"
	// Seed with at least the service user (teams-service) as a member.
	members := &bridgev2.ChatMemberList{
		IsFull: false,
		MemberMap: map[networkid.UserID]bridgev2.ChatMember{
			networkid.UserID("teams-service"): {},
		},
	}
	return &bridgev2.ChatInfo{
		Name:  &name,
		Topic: &topic,
		Members: &bridgev2.ChatMemberList{
			IsFull:           members.IsFull,
			TotalMemberCount: 1,
			MemberMap:        members.MemberMap,
			PowerLevels: &bridgev2.PowerLevelOverrides{
				EventsDefault: ptr.Ptr(0),
				StateDefault:  ptr.Ptr(50),
				Ban:           ptr.Ptr(50),
			},
		},
		Type:        ptr.Ptr(database.RoomTypeDefault),
		CanBackfill: false,
	}, nil
}

// Minimal user info for ghosts; return nil to no-op
func (c *TeamsUserClient) GetUserInfo(ctx context.Context, ghost *bridgev2.Ghost) (*bridgev2.UserInfo, error) {
	return nil, nil
}

func (c *TeamsUserClient) HandleMatrixMessage(ctx context.Context, msg *bridgev2.MatrixMessage) (*bridgev2.MatrixMessageResponse, error) {
	return c.Main.Client.HandleMatrixMessage(ctx, msg)
}

func (c *TeamsUserClient) LogoutRemote(ctx context.Context) {}
