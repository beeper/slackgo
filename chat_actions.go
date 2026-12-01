package slack

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"
)

type AttachmentActionPayload struct {
	Actions      []AttachmentAction `json:"actions"`
	AttachmentID string             `json:"attachment_id"`
	CallbackID   string             `json:"callback_id"`
	ChannelID    string             `json:"channel_id"`
	IsEphemeral  bool               `json:"is_ephemeral"`
	MessageTS    string             `json:"message_ts"`
}

type AttachmentActionParams struct {
	ServiceID string
	Payload   AttachmentActionPayload
}

func (api *Client) AttachmentActionContext(ctx context.Context, params *AttachmentActionParams) error {
	if api == nil {
		return ErrNilClient
	}
	payload, err := json.Marshal(&params.Payload)
	if err != nil {
		return err
	}
	values := url.Values{
		"token":      {api.token},
		"payload":    {string(payload)},
		"service_id": {params.ServiceID},
	}
	response := &SlackResponse{}
	err = api.postMethod(ctx, "chat.attachmentAction", values, response)
	if err != nil {
		return err
	}
	return response.Err()
}

type BlockActionsAction struct {
	ActionID string           `json:"action_id"`
	BlockID  string           `json:"block_id"`
	Type     ActionType       `json:"type"`
	Text     *TextBlockObject `json:"text,omitempty"`
	Value    string           `json:"value,omitempty"`
}

type BlockActionsContainer struct {
	Type         string `json:"type"`
	MessageTS    string `json:"message_ts"`
	AttachmentID int    `json:"attachment_id,omitempty"`
	ChannelID    string `json:"channel_id"`
	IsEphemeral  bool   `json:"is_ephemeral"`
}

type BlockActionsParams struct {
	ServiceID     string
	ServiceTeamID string
	Actions       []BlockActionsAction
	Container     BlockActionsContainer
}

func (api *Client) BlockActionsContext(ctx context.Context, params *BlockActionsParams) error {
	if api == nil {
		return ErrNilClient
	}
	actions, err := json.Marshal(params.Actions)
	if err != nil {
		return err
	}
	container, err := json.Marshal(&params.Container)
	if err != nil {
		return err
	}
	values := url.Values{
		"token":           {api.token},
		"service_id":      {params.ServiceID},
		"service_team_id": {params.ServiceTeamID},
		"client_token":    {fmt.Sprintf("web-%d", time.Now().UnixMilli())},
		"actions":         {string(actions)},
		"container":       {string(container)},
	}
	response := &SlackResponse{}
	err = api.postMethod(ctx, "blocks.actions", values, response)
	if err != nil {
		return err
	}
	return response.Err()
}
