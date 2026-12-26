package slack

import (
	"encoding/json"
)

// RichTextBlock defines a new block of type rich_text.
// More Information: https://api.slack.com/changelog/2019-09-what-they-see-is-what-you-get-and-more-and-less
type RichTextBlock struct {
	Type     MessageBlockType  `json:"type"`
	BlockID  string            `json:"block_id,omitempty"`
	Elements []RichTextElement `json:"elements"`
}

func (b RichTextBlock) BlockType() MessageBlockType {
	return b.Type
}

// ID returns the ID of the block
func (s RichTextBlock) ID() string {
	return s.BlockID
}

func (e *RichTextBlock) UnmarshalJSON(b []byte) error {
	var raw struct {
		Type        MessageBlockType  `json:"type"`
		BlockID     string            `json:"block_id"`
		RawElements []json.RawMessage `json:"elements"`
	}
	if string(b) == "{}" {
		return nil
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	elems := make([]RichTextElement, 0, len(raw.RawElements))
	for _, r := range raw.RawElements {
		var s struct {
			Type RichTextElementType `json:"type"`
		}
		if err := json.Unmarshal(r, &s); err != nil {
			return err
		}
		var elem RichTextElement
		switch s.Type {
		case RTESection:
			elem = &RichTextSection{}
		case RTEList:
			elem = &RichTextList{}
		case RTEQuote:
			elem = &RichTextQuote{}
		case RTEPreformatted:
			elem = &RichTextPreformatted{}
		case RTEHeader:
			elem = &RichTextHeader{}
		case RTEDivider:
			elem = &RichTextDivider{}
		default:
			elems = append(elems, &RichTextUnknown{
				Type: s.Type,
				Raw:  string(r),
			})
			continue
		}
		if err := json.Unmarshal(r, &elem); err != nil {
			return err
		}
		elems = append(elems, elem)
	}
	*e = RichTextBlock{
		Type:     raw.Type,
		BlockID:  raw.BlockID,
		Elements: elems,
	}
	return nil
}

// NewRichTextBlock returns a new instance of RichText Block.
func NewRichTextBlock(blockID string, elements ...RichTextElement) *RichTextBlock {
	return &RichTextBlock{
		Type:     MBTRichText,
		BlockID:  blockID,
		Elements: elements,
	}
}

type RichTextElementType string

type RichTextElement interface {
	RichTextElementType() RichTextElementType
}

const (
	RTEDivider      RichTextElementType = "rich_text_divider"
	RTEHeader       RichTextElementType = "rich_text_header"
	RTEList         RichTextElementType = "rich_text_list"
	RTEPreformatted RichTextElementType = "rich_text_preformatted"
	RTEQuote        RichTextElementType = "rich_text_quote"
	RTESection      RichTextElementType = "rich_text_section"
	RTEUnknown      RichTextElementType = "rich_text_unknown"
)

type RichTextUnknown struct {
	Type RichTextElementType
	Raw  string
}

func (u RichTextUnknown) RichTextElementType() RichTextElementType {
	return u.Type
}

func (u RichTextUnknown) MarshalJSON() ([]byte, error) {
	return []byte(u.Raw), nil
}

type RichTextListElementType string

const (
	RTEListOrdered RichTextListElementType = "ordered"
	RTEListBullet  RichTextListElementType = "bullet"
)

type RichTextList struct {
	Type     RichTextElementType     `json:"type"`
	Elements []RichTextElement       `json:"elements"`
	Style    RichTextListElementType `json:"style"`
	Indent   int                     `json:"indent,omitempty"`
	Border   int                     `json:"border,omitempty"`
	Offset   int                     `json:"offset,omitempty"`
}

// NewRichTextList returns a new rich text list element.
func NewRichTextList(style RichTextListElementType, indent, offset, border int, elements ...RichTextElement) *RichTextList {
	return &RichTextList{
		Type:     RTEList,
		Elements: elements,
		Style:    style,
		Indent:   indent,
		Offset:   offset,
		Border:   border,
	}
}

// RichTextElementType returns the type of the Element
func (s RichTextList) RichTextElementType() RichTextElementType {
	return s.Type
}

func (e *RichTextList) UnmarshalJSON(b []byte) error {
	var raw struct {
		RawElements []json.RawMessage       `json:"elements"`
		Style       RichTextListElementType `json:"style"`
		Indent      int                     `json:"indent"`
		Border      int                     `json:"border"`
		Offset      int                     `json:"offset"`
	}
	if string(b) == "{}" {
		return nil
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	elems := make([]RichTextElement, 0, len(raw.RawElements))
	for _, r := range raw.RawElements {
		var s struct {
			Type RichTextElementType `json:"type"`
		}
		if err := json.Unmarshal(r, &s); err != nil {
			return err
		}
		var elem RichTextElement
		switch s.Type {
		case RTESection:
			elem = &RichTextSection{}
		case RTEList:
			elem = &RichTextList{}
		case RTEQuote:
			elem = &RichTextQuote{}
		case RTEPreformatted:
			elem = &RichTextPreformatted{}
		default:
			elems = append(elems, &RichTextUnknown{
				Type: s.Type,
				Raw:  string(r),
			})
			continue
		}
		if err := json.Unmarshal(r, elem); err != nil {
			return err
		}
		elems = append(elems, elem)
	}
	*e = RichTextList{
		Type:     RTEList,
		Elements: elems,
		Style:    raw.Style,
		Indent:   raw.Indent,
		Border:   raw.Border,
		Offset:   raw.Offset,
	}
	return nil
}

type RichTextSection struct {
	Type     RichTextElementType      `json:"type"`
	Elements []RichTextSectionElement `json:"elements"`
	Border   int                      `json:"border,omitempty"`
}

// RichTextElementType returns the type of the Element
func (s RichTextSection) RichTextElementType() RichTextElementType {
	return s.Type
}

func (e *RichTextSection) UnmarshalJSON(b []byte) error {
	var raw struct {
		RawElements []json.RawMessage   `json:"elements"`
		Type        RichTextElementType `json:"type"`
		Border      int                 `json:"border"`
	}
	if string(b) == "{}" {
		return nil
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	elems := make([]RichTextSectionElement, 0, len(raw.RawElements))
	for _, r := range raw.RawElements {
		var s struct {
			Type RichTextSectionElementType `json:"type"`
		}
		if err := json.Unmarshal(r, &s); err != nil {
			return err
		}
		var elem RichTextSectionElement
		switch s.Type {
		case RTSEText:
			elem = &RichTextSectionTextElement{}
		case RTSEChannel:
			elem = &RichTextSectionChannelElement{}
		case RTSEUser:
			elem = &RichTextSectionUserElement{}
		case RTSEEmoji:
			elem = &RichTextSectionEmojiElement{}
		case RTSELink:
			elem = &RichTextSectionLinkElement{}
		case RTSEMessageMention:
			elem = &RichTextSectionMessageMentionElement{}
		case RTSETeam:
			elem = &RichTextSectionTeamElement{}
		case RTSEUserGroup:
			elem = &RichTextSectionUserGroupElement{}
		case RTSEDate:
			elem = &RichTextSectionDateElement{}
		case RTSEBroadcast:
			elem = &RichTextSectionBroadcastElement{}
		case RTSEAttachmentMention:
			elem = &RichTextSectionAttachmentMentionElement{}
		case RTSECanvas:
			elem = &RichTextSectionCanvasElement{}
		case RTSEColor:
			elem = &RichTextSectionColorElement{}
		default:
			elems = append(elems, &RichTextSectionUnknownElement{
				Type: s.Type,
				Raw:  string(r),
			})
			continue
		}
		if err := json.Unmarshal(r, elem); err != nil {
			return err
		}
		elems = append(elems, elem)
	}
	if raw.Type == "" {
		raw.Type = RTESection
	}
	*e = RichTextSection{
		Type:     raw.Type,
		Elements: elems,
		Border:   raw.Border,
	}
	return nil
}

func NewRichTextQuote(border int, elements ...RichTextSectionElement) *RichTextQuote {
	return &RichTextQuote{
		Type:     RTEQuote,
		Elements: elements,
		Border:   border,
	}
}

func NewRichTextPreformatted(border int, language string, elements ...RichTextSectionElement) *RichTextPreformatted {
	return &RichTextPreformatted{
		Type:     RTEPreformatted,
		Elements: elements,
		Border:   border,
		Language: language,
	}
}

func NewRichTextHeader(level int, elements ...RichTextSectionElement) *RichTextHeader {
	return &RichTextHeader{
		Type:     RTEHeader,
		Elements: elements,
		Level:    level,
	}
}

func NewRichTextDivider() *RichTextDivider {
	return &RichTextDivider{Type: RTEDivider}
}

// NewRichTextSection creates a new rich text section from the provided elements. The
// section type will default to "rich_text_section", as it's the only currently supported
// section type.
func NewRichTextSection(elements ...RichTextSectionElement) *RichTextSection {
	return &RichTextSection{
		Type:     RTESection,
		Elements: elements,
	}
}

type RichTextSectionElementType string

const (
	RTSEAttachmentMention RichTextSectionElementType = "attachment_mention"
	RTSEBroadcast         RichTextSectionElementType = "broadcast"
	RTSECanvas            RichTextSectionElementType = "canvas"
	RTSEChannel           RichTextSectionElementType = "channel"
	RTSEColor             RichTextSectionElementType = "color"
	RTSEDate              RichTextSectionElementType = "date"
	RTSEEmoji             RichTextSectionElementType = "emoji"
	RTSELink              RichTextSectionElementType = "link"
	RTSEMessageMention    RichTextSectionElementType = "message_mention"
	RTSETeam              RichTextSectionElementType = "team"
	RTSEText              RichTextSectionElementType = "text"
	RTSEUser              RichTextSectionElementType = "user"
	RTSEUserGroup         RichTextSectionElementType = "usergroup"

	RTSEUnknown RichTextSectionElementType = "unknown"
)

type RichTextSectionElement interface {
	RichTextSectionElementType() RichTextSectionElementType
}

type RichTextSectionTextStyle struct {
	Bold   bool `json:"bold,omitempty"`
	Italic bool `json:"italic,omitempty"`
	Strike bool `json:"strike,omitempty"`
	Code   bool `json:"code,omitempty"`

	Underline bool `json:"underline,omitempty"`

	Highlight       bool `json:"highlight,omitempty"`
	ClientHighlight bool `json:"client_highlight,omitempty"`
	Unlink          bool `json:"unlink,omitempty"`
}

type RichTextSectionTextElement struct {
	Type  RichTextSectionElementType `json:"type"`
	Text  string                     `json:"text"`
	Style *RichTextSectionTextStyle  `json:"style,omitempty"`
}

func (r RichTextSectionTextElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionTextElement(text string, style *RichTextSectionTextStyle) *RichTextSectionTextElement {
	return &RichTextSectionTextElement{
		Type:  RTSEText,
		Text:  text,
		Style: style,
	}
}

type RichTextSectionChannelElement struct {
	Type      RichTextSectionElementType `json:"type"`
	ChannelID string                     `json:"channel_id"`
	Style     *RichTextSectionTextStyle  `json:"style,omitempty"`
}

func (r RichTextSectionChannelElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionChannelElement(channelID string, style *RichTextSectionTextStyle) *RichTextSectionChannelElement {
	return &RichTextSectionChannelElement{
		Type:      RTSEChannel,
		ChannelID: channelID,
		Style:     style,
	}
}

type RichTextSectionUserElement struct {
	Type   RichTextSectionElementType `json:"type"`
	UserID string                     `json:"user_id"`
	Style  *RichTextSectionTextStyle  `json:"style,omitempty"`
}

func (r RichTextSectionUserElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionUserElement(userID string, style *RichTextSectionTextStyle) *RichTextSectionUserElement {
	return &RichTextSectionUserElement{
		Type:   RTSEUser,
		UserID: userID,
		Style:  style,
	}
}

type RichTextSectionEmojiElement struct {
	Type     RichTextSectionElementType `json:"type"`
	Name     string                     `json:"name"`
	SkinTone int                        `json:"skin_tone,omitempty"`
	Unicode  string                     `json:"unicode,omitempty"`
	Style    *RichTextSectionTextStyle  `json:"style,omitempty"`
}

func (r RichTextSectionEmojiElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionEmojiElement(name string, skinTone int, style *RichTextSectionTextStyle) *RichTextSectionEmojiElement {
	return &RichTextSectionEmojiElement{
		Type:     RTSEEmoji,
		Name:     name,
		SkinTone: skinTone,
		Style:    style,
	}
}

type RichTextSectionLinkElement struct {
	Type  RichTextSectionElementType `json:"type"`
	URL   string                     `json:"url"`
	Text  string                     `json:"text,omitempty"`
	Style *RichTextSectionTextStyle  `json:"style,omitempty"`
}

func (r RichTextSectionLinkElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionLinkElement(url, text string, style *RichTextSectionTextStyle) *RichTextSectionLinkElement {
	return &RichTextSectionLinkElement{
		Type:  RTSELink,
		URL:   url,
		Text:  text,
		Style: style,
	}
}

// RichTextSectionMessageMentionElement represents a link to a specific Slack
// message (e.g. pasting a message permalink into the composer).
type RichTextSectionMessageMentionElement struct {
	Type      RichTextSectionElementType `json:"type"`
	ChannelID string                     `json:"channel_id"`
	MessageTS string                     `json:"message_ts"`
	AuthorID  string                     `json:"author_id,omitempty"`
	Text      string                     `json:"text,omitempty"`
	URL       string                     `json:"url,omitempty"`
	Style     *RichTextSectionTextStyle  `json:"style,omitempty"`
}

func (r RichTextSectionMessageMentionElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionMessageMentionElement(channelID, messageTS, authorID, text, url string, style *RichTextSectionTextStyle) *RichTextSectionMessageMentionElement {
	return &RichTextSectionMessageMentionElement{
		Type:      RTSEMessageMention,
		ChannelID: channelID,
		MessageTS: messageTS,
		AuthorID:  authorID,
		Text:      text,
		URL:       url,
		Style:     style,
	}
}

type RichTextSectionAttachmentMentionElement struct {
	Type                   RichTextSectionElementType `json:"type"`
	URL                    string                     `json:"url"`
	Text                   string                     `json:"text,omitempty"`
	AppID                  string                     `json:"app_id,omitempty"`
	EntityID               string                     `json:"entity_id,omitempty"`
	IconURL                string                     `json:"icon_url,omitempty"`
	IconName               string                     `json:"icon_name,omitempty"`
	ChannelID              string                     `json:"channel_id,omitempty"`
	TS                     string                     `json:"ts,omitempty"`
	FullSizePreviewEnabled bool                       `json:"full_size_preview_enabled,omitempty"`
	ReferenceObjectType    string                     `json:"reference_object_type,omitempty"`
	ProductName            string                     `json:"product_name,omitempty"`
	Style                  *RichTextSectionTextStyle  `json:"style,omitempty"`
}

func (r RichTextSectionAttachmentMentionElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionAttachmentMentionElement(url, text string, style *RichTextSectionTextStyle) *RichTextSectionAttachmentMentionElement {
	return &RichTextSectionAttachmentMentionElement{
		Type:  RTSEAttachmentMention,
		URL:   url,
		Text:  text,
		Style: style,
	}
}

type RichTextSectionCanvasElement struct {
	Type   RichTextSectionElementType `json:"type"`
	FileID string                     `json:"file_id"`
}

func (r RichTextSectionCanvasElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionCanvasElement(fileID string) *RichTextSectionCanvasElement {
	return &RichTextSectionCanvasElement{
		Type:   RTSECanvas,
		FileID: fileID,
	}
}

type RichTextSectionTeamElement struct {
	Type   RichTextSectionElementType `json:"type"`
	TeamID string                     `json:"team_id"`
	Style  *RichTextSectionTextStyle  `json:"style,omitempty"`
}

func (r RichTextSectionTeamElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionTeamElement(teamID string, style *RichTextSectionTextStyle) *RichTextSectionTeamElement {
	return &RichTextSectionTeamElement{
		Type:   RTSETeam,
		TeamID: teamID,
		Style:  style,
	}
}

type RichTextSectionUserGroupElement struct {
	Type        RichTextSectionElementType `json:"type"`
	UsergroupID string                     `json:"usergroup_id"`
	Style       *RichTextSectionTextStyle  `json:"style,omitempty"`
}

func (r RichTextSectionUserGroupElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionUserGroupElement(usergroupID string) *RichTextSectionUserGroupElement {
	return &RichTextSectionUserGroupElement{
		Type:        RTSEUserGroup,
		UsergroupID: usergroupID,
	}
}

type RichTextSectionDateElement struct {
	Type      RichTextSectionElementType `json:"type"`
	Timestamp JSONTime                   `json:"timestamp"`
	Format    string                     `json:"format"`
	URL       *string                    `json:"url,omitempty"`
	Fallback  *string                    `json:"fallback,omitempty"`
}

func (r RichTextSectionDateElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionDateElement(timestamp int64, format string, url *string, fallback *string) *RichTextSectionDateElement {
	return &RichTextSectionDateElement{
		Type:      RTSEDate,
		Timestamp: JSONTime(timestamp),
		Format:    format,
		URL:       url,
		Fallback:  fallback,
	}
}

type RichTextBroadcastRange string

const (
	RichTextBroadcastRangeChannel  RichTextBroadcastRange = "channel"
	RichTextBroadcastRangeHere     RichTextBroadcastRange = "here"
	RichTextBroadcastRangeEveryone RichTextBroadcastRange = "everyone"
)

type RichTextSectionBroadcastElement struct {
	Type  RichTextSectionElementType `json:"type"`
	Range RichTextBroadcastRange     `json:"range"`
}

func (r RichTextSectionBroadcastElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionBroadcastElement(rangeVal RichTextBroadcastRange) *RichTextSectionBroadcastElement {
	return &RichTextSectionBroadcastElement{
		Type:  RTSEBroadcast,
		Range: rangeVal,
	}
}

type RichTextSectionColorElement struct {
	Type  RichTextSectionElementType `json:"type"`
	Value string                     `json:"value"`
}

func (r RichTextSectionColorElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func NewRichTextSectionColorElement(value string) *RichTextSectionColorElement {
	return &RichTextSectionColorElement{
		Type:  RTSEColor,
		Value: value,
	}
}

type RichTextSectionUnknownElement struct {
	Type RichTextSectionElementType `json:"type"`
	Raw  string
}

func (r RichTextSectionUnknownElement) RichTextSectionElementType() RichTextSectionElementType {
	return r.Type
}

func (r RichTextSectionUnknownElement) MarshalJSON() ([]byte, error) {
	return []byte(r.Raw), nil
}

// RichTextQuote represents rich_text_quote element type.
type RichTextQuote struct {
	Type     RichTextElementType      `json:"type"`
	Elements []RichTextSectionElement `json:"elements"`
	Border   int                      `json:"border,omitempty"`
}

// RichTextElementType returns the type of the Element
func (s *RichTextQuote) RichTextElementType() RichTextElementType {
	return s.Type
}

func (s *RichTextQuote) UnmarshalJSON(b []byte) error {
	// reusing the RichTextSection struct, as it's the same as RichTextQuote.
	var rts RichTextSection
	if err := json.Unmarshal(b, &rts); err != nil {
		return err
	}
	var standalone struct {
		Border int `json:"border"`
	}
	if err := json.Unmarshal(b, &standalone); err != nil {
		return err
	}
	*s = RichTextQuote{
		Type:     RTEQuote,
		Elements: rts.Elements,
		Border:   standalone.Border,
	}
	return nil
}

// RichTextPreformatted represents rich_text_quote element type.
type RichTextPreformatted struct {
	Type     RichTextElementType      `json:"type"`
	Elements []RichTextSectionElement `json:"elements"`
	Border   int                      `json:"border"`
	Language string                   `json:"language,omitempty"`
}

// RichTextElementType returns the type of the Element
func (s *RichTextPreformatted) RichTextElementType() RichTextElementType {
	return s.Type
}

func (s *RichTextPreformatted) UnmarshalJSON(b []byte) error {
	// reusing the RichTextSection struct, as it's the same as RichTextPreformatted.
	var rts RichTextSection
	if err := json.Unmarshal(b, &rts); err != nil {
		return err
	}
	// we define standalone fields because we need to unmarshal the border
	// field.  We can not directly unmarshal the data into
	// RichTextPreformatted because it will cause an infinite loop.  We also
	// can not define a struct with embedded RichTextSection and Border fields
	// because the json package will not unmarshal the data into the
	// standalone fields, once it sees UnmarshalJSON method on the embedded
	// struct.  The drawback is that we have to process the data twice, and
	// have to define a standalone struct with the same set of fields as the
	// original struct, which may become a maintenance burden (i.e. update the
	// fields in two places, should it ever change).
	var standalone struct {
		Border   int    `json:"border"`
		Language string `json:"language"`
	}
	if err := json.Unmarshal(b, &standalone); err != nil {
		return err
	}
	*s = RichTextPreformatted{
		Type:     RTEPreformatted,
		Elements: rts.Elements,
		Border:   standalone.Border,
		Language: standalone.Language,
	}
	return nil
}

type RichTextHeader struct {
	Type     RichTextElementType      `json:"type"`
	Elements []RichTextSectionElement `json:"elements"`
	Level    int                      `json:"level,omitempty"`
}

func (s *RichTextHeader) RichTextElementType() RichTextElementType {
	return s.Type
}

func (s *RichTextHeader) UnmarshalJSON(b []byte) error {
	var rts RichTextSection
	if err := json.Unmarshal(b, &rts); err != nil {
		return err
	}
	var standalone struct {
		Level int `json:"level"`
	}
	if err := json.Unmarshal(b, &standalone); err != nil {
		return err
	}
	*s = RichTextHeader{
		Type:     RTEHeader,
		Elements: rts.Elements,
		Level:    standalone.Level,
	}
	return nil
}

type RichTextDivider struct {
	Type RichTextElementType `json:"type"`
}

func (s *RichTextDivider) RichTextElementType() RichTextElementType {
	return s.Type
}
