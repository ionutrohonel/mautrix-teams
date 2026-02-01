package teamsconnector

import (
	"context"
	"fmt"

	"maunium.net/go/mautrix/bridgev2"
	"maunium.net/go/mautrix/bridgev2/database"
	"maunium.net/go/mautrix/bridgev2/networkid"
)

type TeamsClient struct {
	Main *TeamsConnector
}

// HandleMatrixMessage: text-only MVP. Sends to Config.DefaultChatID via Graph API.
func (t *TeamsClient) HandleMatrixMessage(ctx context.Context, msg *bridgev2.MatrixMessage) (*bridgev2.MatrixMessageResponse, error) {
	if t.Main == nil || t.Main.Graph == nil {
		return nil, fmt.Errorf("graph client not initialized")
	}
	if msg.Content == nil || msg.Content.Body == "" {
		return nil, fmt.Errorf("empty message body")
	}
	chatID := t.Main.Config.DefaultChatID
	if chatID == "" {
		return nil, fmt.Errorf("default_chat_id is not configured")
	}

	idStr, created, err := t.Main.Graph.SendMessage(ctx, chatID, msg.Content.Body)
	if err != nil {
		return nil, err
	}
	id := networkid.MessageID(fmt.Sprintf("teams:%s:%s", chatID, idStr))
	return &bridgev2.MatrixMessageResponse{
		DB: &database.Message{ID: id, Timestamp: created},
	}, nil
}
