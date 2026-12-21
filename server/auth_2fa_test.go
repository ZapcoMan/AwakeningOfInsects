package server

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestTwoFAChallengeIsNotASessionToken(t *testing.T) {
	key := []byte("test-only-signing-key-32-characters")
	challenge, err := signTwoFAChallenge(key)
	if err != nil {
		t.Fatalf("signTwoFAChallenge: %v", err)
	}
	if !verifyTwoFAChallenge(challenge, key) {
		t.Fatal("challenge must verify with the same key")
	}
	if verifyJWT(challenge, key) {
		t.Fatal("2FA challenge token must not be accepted as a session token")
	}
	if verifyTwoFAChallenge(challenge, []byte("another-signing-key-32-characters")) {
		t.Fatal("challenge must not verify with a different key")
	}
	session, err := signJWT(key)
	if err != nil {
		t.Fatalf("signJWT: %v", err)
	}
	if !verifyJWT(session, key) {
		t.Fatal("session token must verify")
	}
	if verifyTwoFAChallenge(session, key) {
		t.Fatal("session token must not be accepted as a 2FA challenge")
	}
}

func TestTwoFAChallengeRejectsExpiredAndTampered(t *testing.T) {
	key := []byte("test-only-signing-key-32-characters")
	if verifyTwoFAChallenge("", key) {
		t.Fatal("empty challenge must be rejected")
	}
	if verifyTwoFAChallenge("not.a.jwt", key) {
		t.Fatal("malformed challenge must be rejected")
	}
	// 过期挑战即使签名、受众与主题都正确也必须拒绝。
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "惊蛰",
		Audience:  jwt.ClaimStrings{authTwoFAChallengeAudience},
		IssuedAt:  jwt.NewNumericDate(time.Now().Add(-10 * time.Minute)),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-5 * time.Minute)),
	}).SignedString(key)
	if err != nil {
		t.Fatalf("sign expired challenge: %v", err)
	}
	if verifyTwoFAChallenge(expired, key) {
		t.Fatal("expired challenge must be rejected")
	}
	// 无 audience 的普通会话令牌不能用于第二步登录。
	session, _ := signJWT(key)
	if verifyTwoFAChallenge(session, key) {
		t.Fatal("session token without 2FA audience must be rejected")
	}
}

func TestWriteLoginLockedResponse(t *testing.T) {
	w := httptest.NewRecorder()
	writeLoginLocked(w, 90*time.Second)
	if w.Code != 429 {
		t.Fatalf("status=%d want 429", w.Code)
	}
	var payload struct {
		Error  string         `json:"error"`
		Code   string         `json:"code"`
		Params map[string]any `json:"params"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Code != "too_many_attempts" {
		t.Fatalf("code=%q want too_many_attempts", payload.Code)
	}
	if !strings.Contains(payload.Error, "2 分钟") {
		t.Fatalf("message=%q should mention 2 minutes", payload.Error)
	}
	if payload.Params["retry_after"] != float64(90) || payload.Params["minutes"] != float64(2) {
		t.Fatalf("params=%v want retry_after=90 minutes=2", payload.Params)
	}
	// 不足一秒也至少回报 1 秒，避免前端显示 0 秒。
	w2 := httptest.NewRecorder()
	writeLoginLocked(w2, 200*time.Millisecond)
	if !strings.Contains(w2.Body.String(), `"retry_after":1`) {
		t.Fatalf("sub-second retry should round up to 1s: %s", w2.Body.String())
	}
}

func TestIsNumericCode(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"", false},
		{"123456", true},
		{"12345a", false},
		{" 123456", false},
		{"１２３４５６", false},
	} {
		if got := isNumericCode(tc.in); got != tc.want {
			t.Fatalf("isNumericCode(%q)=%v want %v", tc.in, got, tc.want)
		}
	}
}
