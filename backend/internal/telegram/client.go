package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

// WebAppInfo opens our mobile-ready Control Plane directly inside Telegram as a Mini App.
type WebAppInfo struct {
	URL string `json:"url"`
}

// InlineKeyboardButton represents a Bot API 10.x inline keyboard button (supports colored style & web_app).
type InlineKeyboardButton struct {
	Text         string      `json:"text"`
	Style        string      `json:"style,omitempty"` // "primary" (blue), "success" (green), "danger" (red)
	CallbackData string      `json:"callback_data,omitempty"`
	URL          string      `json:"url,omitempty"`
	WebApp       *WebAppInfo `json:"web_app,omitempty"`
}

// InlineKeyboardMarkup represents an inline keyboard attached to a message.
type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}

// BotCommand registers a slash command in Telegram's native command menu.
type BotCommand struct {
	Command     string `json:"command"`
	Description string `json:"description"`
}

// InputRichMessage represents a Bot API 10.1–10.5 Rich Message payload.
type InputRichMessage struct {
	HTML                string                  `json:"html,omitempty"`
	Media               []InputRichMessageMedia `json:"media,omitempty"`
	SkipEntityDetection bool                    `json:"skip_entity_detection,omitempty"`
}

// InputRichMessageMedia binds an ID used in tg://photo?id=... to an uploaded or referenced media object.
type InputRichMessageMedia struct {
	ID    string          `json:"id"`
	Media InputMediaPhoto `json:"media"`
}

type InputMediaPhoto struct {
	Type  string `json:"type"`  // always "photo"
	Media string `json:"media"` // "attach://<name>" or file_id
}

// RichPhotoAttachment pairs an attachment ID (referenced as tg://photo?id=<ID>) with PNG bytes.
type RichPhotoAttachment struct {
	ID       string
	Filename string
	Data     []byte
}

// Update represents an incoming Telegram update from getUpdates (Bot API 10.5).
type Update struct {
	UpdateID      int64          `json:"update_id"`
	Message       *Message       `json:"message,omitempty"`
	CallbackQuery *CallbackQuery `json:"callback_query,omitempty"`
}

type Message struct {
	MessageID int64  `json:"message_id"`
	Chat      Chat   `json:"chat"`
	From      *User  `json:"from,omitempty"`
	Text      string `json:"text,omitempty"`
	Caption   string `json:"caption,omitempty"`
}

type Chat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type User struct {
	ID        int64  `json:"id"`
	Username  string `json:"username,omitempty"`
	FirstName string `json:"first_name,omitempty"`
}

type CallbackQuery struct {
	ID      string   `json:"id"`
	From    User     `json:"from"`
	Message *Message `json:"message,omitempty"`
	Data    string   `json:"data,omitempty"`
}

type apiResponse struct {
	OK          bool            `json:"ok"`
	Description string          `json:"description,omitempty"`
	ErrorCode   int             `json:"error_code,omitempty"`
	Result      json.RawMessage `json:"result,omitempty"`
}

// Client is a high-throughput, HTTP/2-multiplexed Telegram Bot API 10.5 client.
type Client struct {
	token       string
	chatID      string
	http        *http.Client
	pollHTTP    *http.Client
	lastCallSec atomic.Int64
}

func newFastIPv4Transport(maxIdle int) *http.Transport {
	dialer := &net.Dialer{
		Timeout:   6 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	return &http.Transport{
		DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			// Prefer IPv4 to avoid Happy Eyeballs stalls on VPSs without IPv6 routes to api.telegram.org
			return dialer.DialContext(ctx, "tcp4", addr)
		},
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          maxIdle,
		MaxIdleConnsPerHost:   maxIdle,
		IdleConnTimeout:       120 * time.Second,
		TLSHandshakeTimeout:   6 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
}

func NewClient(token, chatID string) *Client {
	return &Client{
		token:    strings.TrimSpace(token),
		chatID:   strings.TrimSpace(chatID),
		http:     &http.Client{Timeout: 20 * time.Second, Transport: newFastIPv4Transport(16)},
		pollHTTP: &http.Client{Timeout: 40 * time.Second, Transport: newFastIPv4Transport(4)},
	}
}

// StartKeepAlive keeps the TLS 1.3 HTTP/2 connection to api.telegram.org warm 24/7
// so button clicks never pay a ~480ms cold TLS handshake penalty.
func (c *Client) StartKeepAlive(ctx context.Context) {
	if !c.Configured() {
		return
	}
	go func() {
		// Immediate warmup on boot
		wctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		_, _ = c.callJSON(wctx, c.http, "getMe", map[string]interface{}{})
		cancel()

		t := time.NewTicker(42 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if time.Now().Unix()-c.lastCallSec.Load() >= 38 {
					pctx, pcancel := context.WithTimeout(ctx, 8*time.Second)
					_, _ = c.callJSON(pctx, c.http, "getMe", map[string]interface{}{})
					pcancel()
				}
			}
		}
	}()
}

func (c *Client) Configured() bool {
	return c != nil && c.token != "" && c.chatID != ""
}

func (c *Client) ChatID() string {
	if c == nil {
		return ""
	}
	return c.chatID
}

func (c *Client) apiURL(method string) string {
	return fmt.Sprintf("https://api.telegram.org/bot%s/%s", c.token, method)
}

func (c *Client) callJSON(ctx context.Context, cli *http.Client, method string, payload interface{}) (json.RawMessage, error) {
	if !c.Configured() {
		return nil, fmt.Errorf("telegram not configured")
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.apiURL(method), bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if cli == c.http {
		c.lastCallSec.Store(time.Now().Unix())
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	var parsed apiResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("telegram %s http %d: %s", method, resp.StatusCode, string(body))
	}
	if !parsed.OK {
		return nil, fmt.Errorf("telegram %s error %d: %s", method, parsed.ErrorCode, parsed.Description)
	}
	return parsed.Result, nil
}

func (c *Client) callMultipart(ctx context.Context, method string, fields map[string]string, files []RichPhotoAttachment) (json.RawMessage, error) {
	if !c.Configured() {
		return nil, fmt.Errorf("telegram not configured")
	}
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	for _, f := range files {
		fw, err := mw.CreateFormFile(f.ID, f.Filename)
		if err != nil {
			return nil, err
		}
		if _, err := fw.Write(f.Data); err != nil {
			return nil, err
		}
	}
	_ = mw.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.apiURL(method), &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	c.lastCallSec.Store(time.Now().Unix())
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	var parsed apiResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("telegram %s http %d: %s", method, resp.StatusCode, string(body))
	}
	if !parsed.OK {
		return nil, fmt.Errorf("telegram %s error %d: %s", method, parsed.ErrorCode, parsed.Description)
	}
	return parsed.Result, nil
}

// SendRichMessage sends a Bot API 10.1–10.5 Rich Message (native tables, <details>, embedded PNGs, styled buttons).
func (c *Client) SendRichMessage(ctx context.Context, chatID, richHTML string, photos []RichPhotoAttachment, markup *InlineKeyboardMarkup, silent bool) (int64, error) {
	if chatID == "" {
		chatID = c.chatID
	}
	rm := InputRichMessage{
		HTML:                clampText(richHTML, 32000),
		SkipEntityDetection: true,
	}
	for _, p := range photos {
		rm.Media = append(rm.Media, InputRichMessageMedia{
			ID: p.ID,
			Media: InputMediaPhoto{
				Type:  "photo",
				Media: "attach://" + p.ID,
			},
		})
	}

	var res json.RawMessage
	var err error
	if len(photos) == 0 {
		payload := map[string]interface{}{
			"chat_id":              chatID,
			"rich_message":         rm,
			"disable_notification": silent,
		}
		if markup != nil {
			payload["reply_markup"] = markup
		}
		res, err = c.callJSON(ctx, c.http, "sendRichMessage", payload)
	} else {
		rmJSON, _ := json.Marshal(rm)
		fields := map[string]string{
			"chat_id":      chatID,
			"rich_message": string(rmJSON),
		}
		if silent {
			fields["disable_notification"] = "true"
		}
		if markup != nil {
			if mJSON, merr := json.Marshal(markup); merr == nil {
				fields["reply_markup"] = string(mJSON)
			}
		}
		res, err = c.callMultipart(ctx, "sendRichMessage", fields, photos)
	}
	if err != nil {
		return 0, err
	}
	var msg struct {
		MessageID int64 `json:"message_id"`
	}
	_ = json.Unmarshal(res, &msg)
	return msg.MessageID, nil
}

// EditRichMessage updates an existing Rich Message in place via editMessageText(rich_message) (supports embedded photos!).
func (c *Client) EditRichMessage(ctx context.Context, chatID string, messageID int64, richHTML string, photos []RichPhotoAttachment, markup *InlineKeyboardMarkup) error {
	if chatID == "" {
		chatID = c.chatID
	}
	rm := InputRichMessage{
		HTML:                clampText(richHTML, 32000),
		SkipEntityDetection: true,
	}
	for _, p := range photos {
		rm.Media = append(rm.Media, InputRichMessageMedia{
			ID: p.ID,
			Media: InputMediaPhoto{
				Type:  "photo",
				Media: "attach://" + p.ID,
			},
		})
	}

	var err error
	if len(photos) == 0 {
		payload := map[string]interface{}{
			"chat_id":      chatID,
			"message_id":   messageID,
			"rich_message": rm,
		}
		if markup != nil {
			payload["reply_markup"] = markup
		}
		_, err = c.callJSON(ctx, c.http, "editMessageText", payload)
	} else {
		rmJSON, _ := json.Marshal(rm)
		fields := map[string]string{
			"chat_id":      chatID,
			"message_id":   fmt.Sprintf("%d", messageID),
			"rich_message": string(rmJSON),
		}
		if markup != nil {
			if mJSON, merr := json.Marshal(markup); merr == nil {
				fields["reply_markup"] = string(mJSON)
			}
		}
		_, err = c.callMultipart(ctx, "editMessageText", fields, photos)
	}
	if err != nil && strings.Contains(err.Error(), "message is not modified") {
		return nil
	}
	return err
}

// EditReplyMarkup updates only the inline keyboard of an existing Telegram message.
func (c *Client) EditReplyMarkup(ctx context.Context, chatID string, messageID int64, markup *InlineKeyboardMarkup) error {
	if chatID == "" {
		chatID = c.chatID
	}
	payload := map[string]interface{}{
		"chat_id":    chatID,
		"message_id": messageID,
	}
	if markup != nil {
		payload["reply_markup"] = markup
	}
	_, err := c.callJSON(ctx, c.http, "editMessageReplyMarkup", payload)
	if err != nil && strings.Contains(err.Error(), "message is not modified") {
		return nil
	}
	return err
}

// SendMessage sends a classic HTML fallback message.
func (c *Client) SendMessage(ctx context.Context, chatID, htmlText string, markup *InlineKeyboardMarkup, silent bool) (int64, error) {
	if chatID == "" {
		chatID = c.chatID
	}
	payload := map[string]interface{}{
		"chat_id":              chatID,
		"text":                 clampText(htmlText, 4050),
		"parse_mode":           "HTML",
		"link_preview_options": map[string]bool{"is_disabled": true},
		"disable_notification": silent,
	}
	if markup != nil {
		payload["reply_markup"] = markup
	}
	res, err := c.callJSON(ctx, c.http, "sendMessage", payload)
	if err != nil {
		return 0, err
	}
	var msg struct {
		MessageID int64 `json:"message_id"`
	}
	_ = json.Unmarshal(res, &msg)
	return msg.MessageID, nil
}

// SendPhoto uploads a standalone PNG fallback with HTML caption.
func (c *Client) SendPhoto(ctx context.Context, chatID string, pngBytes []byte, filename, htmlCaption string, markup *InlineKeyboardMarkup, silent bool) (int64, error) {
	if chatID == "" {
		chatID = c.chatID
	}
	fields := map[string]string{
		"chat_id":    chatID,
		"parse_mode": "HTML",
	}
	if htmlCaption != "" {
		fields["caption"] = clampText(htmlCaption, 1000)
	}
	if silent {
		fields["disable_notification"] = "true"
	}
	if markup != nil {
		if mraw, err := json.Marshal(markup); err == nil {
			fields["reply_markup"] = string(mraw)
		}
	}
	res, err := c.callMultipart(ctx, "sendPhoto", fields, []RichPhotoAttachment{
		{ID: "photo", Filename: filename, Data: pngBytes},
	})
	if err != nil {
		return 0, err
	}
	var msg struct {
		MessageID int64 `json:"message_id"`
	}
	_ = json.Unmarshal(res, &msg)
	return msg.MessageID, nil
}

// AnswerCallbackQuery dismisses Telegram's spinner and shows an optional toast.
func (c *Client) AnswerCallbackQuery(ctx context.Context, callbackID, text string, showAlert bool) error {
	payload := map[string]interface{}{
		"callback_query_id": callbackID,
		"show_alert":        showAlert,
	}
	if text != "" {
		payload["text"] = clampText(text, 190)
	}
	_, err := c.callJSON(ctx, c.http, "answerCallbackQuery", payload)
	return err
}

// SendChatAction triggers typing or upload_photo indicator in Telegram.
func (c *Client) SendChatAction(ctx context.Context, chatID, action string) {
	if chatID == "" {
		chatID = c.chatID
	}
	_, _ = c.callJSON(ctx, c.http, "sendChatAction", map[string]interface{}{
		"chat_id": chatID,
		"action":  action,
	})
}

// SetMyCommands registers the slash command menu in Telegram.
func (c *Client) SetMyCommands(ctx context.Context, commands []BotCommand) error {
	_, err := c.callJSON(ctx, c.http, "setMyCommands", map[string]interface{}{
		"commands": commands,
	})
	return err
}

// GetUpdates performs long polling for incoming messages and callbacks.
func (c *Client) GetUpdates(ctx context.Context, offset int64, timeoutSec int) ([]Update, error) {
	payload := map[string]interface{}{
		"offset":          offset,
		"timeout":         timeoutSec,
		"allowed_updates": []string{"message", "callback_query"},
	}
	res, err := c.callJSON(ctx, c.pollHTTP, "getUpdates", payload)
	if err != nil {
		return nil, err
	}
	var updates []Update
	if err := json.Unmarshal(res, &updates); err != nil {
		return nil, err
	}
	return updates, nil
}

// EscapeHTML escapes text safely for Telegram HTML / Rich HTML.
func EscapeHTML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;").Replace(s)
}

func clampText(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes-3]) + "..."
}
