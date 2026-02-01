package teamsconnector

import (
	"fmt"

	"maunium.net/go/mautrix/bridgev2/networkid"
)

func MakePortalID(chatID string) networkid.PortalID {
	// Portal IDs in Bridge v2 are per-connector; no need to prefix with network name
	return networkid.PortalID(chatID)
}

func MakePortalKey(chatID string) networkid.PortalKey {
	return networkid.PortalKey{ID: MakePortalID(chatID)}
}

func MakeMessageID(chatID, msgID string) networkid.MessageID {
	return networkid.MessageID(fmt.Sprintf("teams:%s:%s", chatID, msgID))
}

func MakeUserID(teamsUserID string) networkid.UserID {
	return networkid.UserID("teams-" + teamsUserID)
}
