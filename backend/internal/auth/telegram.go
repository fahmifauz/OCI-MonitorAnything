package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type tgWebAppUser struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
}

func hmacSHA256(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}

// VerifyTelegramInitData cryptographically verifies Telegram Mini App window.Telegram.WebApp.initData
// per https://core.telegram.org/bots/webapps#validating-data-received-via-the-mini-app
// and enforces strict single-owner whitelist matching allowedUserID.
func VerifyTelegramInitData(initData, botToken string, allowedUserID int64, maxAge time.Duration) (int64, string, error) {
	initData = strings.TrimSpace(initData)
	botToken = strings.TrimSpace(botToken)
	if initData == "" {
		return 0, "", fmt.Errorf("missing Telegram Mini App session data")
	}
	if botToken == "" || allowedUserID == 0 {
		return 0, "", fmt.Errorf("Telegram authentication is not configured")
	}

	vals, err := url.ParseQuery(initData)
	if err != nil {
		return 0, "", fmt.Errorf("invalid Telegram initData format")
	}
	gotHash := strings.ToLower(strings.TrimSpace(vals.Get("hash")))
	if gotHash == "" {
		return 0, "", fmt.Errorf("missing Telegram signature hash")
	}
	vals.Del("hash")

	// Build sorted data_check_string
	keys := make([]string, 0, len(vals))
	for k := range vals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, k := range keys {
		lines = append(lines, k+"="+vals.Get(k))
	}
	dataCheckString := strings.Join(lines, "\n")

	// secret_key = HMAC_SHA256(key="WebAppData", data=bot_token)
	secretKey := hmacSHA256([]byte("WebAppData"), []byte(botToken))
	expectedHash := hex.EncodeToString(hmacSHA256(secretKey, []byte(dataCheckString)))
	if subtle.ConstantTimeCompare([]byte(gotHash), []byte(expectedHash)) != 1 {
		return 0, "", fmt.Errorf("invalid Telegram signature")
	}

	// Verify auth_date freshness (anti-replay)
	authDate, err := strconv.ParseInt(vals.Get("auth_date"), 10, 64)
	if err != nil || authDate <= 0 {
		return 0, "", fmt.Errorf("invalid Telegram auth timestamp")
	}
	now := time.Now().Unix()
	if authDate > now+60 {
		return 0, "", fmt.Errorf("Telegram auth timestamp is in the future")
	}
	if maxAge > 0 && now-authDate > int64(maxAge.Seconds()) {
		return 0, "", fmt.Errorf("Telegram session expired; please reopen the Mini App")
	}

	// Parse user JSON and enforce strict owner whitelist
	userRaw := vals.Get("user")
	if userRaw == "" {
		return 0, "", fmt.Errorf("missing Telegram user payload")
	}
	var u tgWebAppUser
	if err := json.Unmarshal([]byte(userRaw), &u); err != nil {
		return 0, "", fmt.Errorf("invalid Telegram user payload")
	}
	if u.ID != allowedUserID {
		return u.ID, u.Username, fmt.Errorf("Telegram user %d is not authorized", u.ID)
	}
	return u.ID, u.Username, nil
}
