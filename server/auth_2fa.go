package server

import (
	"fmt"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ZapcoMan/AwakeningOfInsects/db"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// 两步验证（TOTP）配置键与登录挑战参数。
// 密钥与恢复码摘要与密码哈希一样存放在 settings 表，接口响应绝不回显密钥/摘要。
const (
	authTOTPEnabledKey       = "auth.totp_enabled"
	authTOTPSecretKey        = "auth.totp_secret"
	authTOTPRecoveryKey      = "auth.totp_recovery_codes"
	authTOTPPendingSecretKey = "auth.totp_pending_secret"

	authTwoFAChallengeAudience = "awakeningofinsects-2fa-challenge"
	authTwoFAChallengeTTL      = 5 * time.Minute
)

// loginLimiter 懒初始化 Server 的登录限速器。
func (s *Server) loginLimiter() *loginRateLimiter {
	s.authLimitOnce.Do(func() {
		s.authLimit = newLoginRateLimiter(maxLoginFailures, loginFailureWindow, loginLockout)
	})
	return s.authLimit
}

// signTwoFAChallenge 签发通过密码校验后的短期挑战令牌（5 分钟），
// 它只能用于 /api/auth/login/2fa，不能作为正式会话令牌。
func signTwoFAChallenge(key []byte) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "惊蛰",
		Audience:  jwt.ClaimStrings{authTwoFAChallengeAudience},
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(authTwoFAChallengeTTL)),
	}).SignedString(key)
}

// verifyTwoFAChallenge 校验挑战令牌的签名、受众、主题与有效期。
func verifyTwoFAChallenge(tokenStr string, key []byte) bool {
	tokenStr = strings.TrimSpace(tokenStr)
	if tokenStr == "" {
		return false
	}
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(*jwt.Token) (any, error) {
		return key, nil
	}, jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithAudience(authTwoFAChallengeAudience),
		jwt.WithSubject("惊蛰"),
		jwt.WithExpirationRequired(),
	)
	return err == nil
}

// requireAuthToken 在 /api/auth/* 这类被 requireAuth 豁免的路径里自行校验 JWT。
func (s *Server) requireAuthToken(w http.ResponseWriter, r *http.Request) bool {
	if !verifyJWT(extractToken(r), s.jwtKey) {
		writeProductError(w, 401, "unauthorized", "未授权", nil)
		return false
	}
	return true
}

// recordAuthAudit 追加一条管理员登录审计；审计写入失败只记日志，不影响认证主流程。
func (s *Server) recordAuthAudit(r *http.Request, event, username string, success bool, detail string) {
	if s == nil || s.m == nil || s.m.pg == nil {
		return
	}
	entry := db.AuthAuditEntry{Event: event, Username: username, Success: success, Detail: detail}
	if r != nil {
		entry.RemoteIP = loginClientIP(r)
		entry.UserAgent = truncateRunes(strings.TrimSpace(r.UserAgent()), 256)
	}
	if err := s.m.pg.InsertAuthAudit(entry); err != nil {
		log.Printf("[auth] 写入登录审计失败: %v", err)
	}
}

// writeLoginLocked 返回 429 与剩余锁定时间（秒与分钟），供前端提示。
func writeLoginLocked(w http.ResponseWriter, retry time.Duration) {
	seconds := int(math.Ceil(retry.Seconds()))
	if seconds < 1 {
		seconds = 1
	}
	minutes := int(math.Ceil(retry.Minutes()))
	if minutes < 1 {
		minutes = 1
	}
	writeProductError(w, 429, "too_many_attempts",
		fmt.Sprintf("登录失败次数过多，请在 %d 分钟后重试", minutes),
		map[string]any{"retry_after": seconds, "minutes": minutes})
}

// verifyAdminPassword 校验当前管理员密码；失败时已写出错误响应。
func (s *Server) verifyAdminPassword(w http.ResponseWriter, pg *db.DB, password string) bool {
	hash, ok, err := pg.GetSetting(authPassKey)
	if err != nil {
		writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
		return false
	}
	if !ok || hash == "" {
		writeProductError(w, 403, "password_not_initialized", "密码未初始化，请先设置密码", nil)
		return false
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		writeProductError(w, 401, "invalid_password", "密码错误", nil)
		return false
	}
	return true
}

// isNumericCode 报告 s 是否恰好由 ASCII 数字组成。
func isNumericCode(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// verifySecondFactor 校验动态码（6 位数字）或恢复码（一次性）；
// 恢复码命中时会立即从已保存摘要列表中移除。
func verifySecondFactor(pg *db.DB, code string) (matched bool, usedRecovery bool, err error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return false, false, nil
	}
	if len(code) == totpDigits && isNumericCode(code) {
		secret, ok, gerr := pg.GetSetting(authTOTPSecretKey)
		if gerr != nil {
			return false, false, gerr
		}
		if !ok || secret == "" {
			return false, false, nil
		}
		return verifyTOTP(secret, code, time.Now()), false, nil
	}
	raw, ok, gerr := pg.GetSetting(authTOTPRecoveryKey)
	if gerr != nil {
		return false, false, gerr
	}
	if !ok || strings.TrimSpace(raw) == "" {
		return false, false, nil
	}
	remaining, hit, cerr := consumeRecoveryCode(raw, code)
	if cerr != nil {
		return false, false, cerr
	}
	if !hit {
		return false, false, nil
	}
	if err := pg.SetSetting(authTOTPRecoveryKey, remaining); err != nil {
		return false, false, err
	}
	return true, true, nil
}

// GET /api/auth/2fa/status — 当前两步验证状态（不返回密钥或恢复码）。
func (s *Server) authTwoFAStatus(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuthToken(w, r) {
		return
	}
	pg := s.pg(w)
	if pg == nil {
		return
	}
	enabled, _, err := pg.GetSetting(authTOTPEnabledKey)
	if err != nil {
		writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
		return
	}
	secret, _, err := pg.GetSetting(authTOTPSecretKey)
	if err != nil {
		writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
		return
	}
	recovery, _, err := pg.GetSetting(authTOTPRecoveryKey)
	if err != nil {
		writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
		return
	}
	pending, _, _ := pg.GetSetting(authTOTPPendingSecretKey)
	writeJSON(w, 200, map[string]any{
		"enabled":                  enabled == "1" && secret != "",
		"pending":                  pending != "",
		"recovery_codes_remaining": remainingRecoveryCodes(recovery),
	})
}

// POST /api/auth/2fa/setup — 生成待绑定的 TOTP 密钥与 otpauth 链接（已启用时拒绝）。
func (s *Server) authTwoFASetup(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuthToken(w, r) {
		return
	}
	pg := s.pg(w)
	if pg == nil {
		return
	}
	enabled, _, err := pg.GetSetting(authTOTPEnabledKey)
	if err != nil {
		writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
		return
	}
	if enabled == "1" {
		writeProductError(w, 403, "totp_already_enabled", "两步验证已启用，如需更换请先关闭", nil)
		return
	}
	secret, err := generateTOTPSecret()
	if err != nil {
		writeProductError(w, 500, "totp_generate_failed", "生成两步验证密钥失败", nil)
		return
	}
	if err := pg.SetSetting(authTOTPPendingSecretKey, secret); err != nil {
		writeProductError(w, 500, "save_failed", "保存失败: "+err.Error(), nil)
		return
	}
	writeJSON(w, 200, map[string]any{
		"secret":      secret,
		"otpauth_url": otpauthURI(secret),
		"issuer":      totpIssuer,
		"account":     totpAccount,
	})
}

// POST /api/auth/2fa/enable — 用 6 位动态码确认绑定；成功时一次性返回恢复码明文。
func (s *Server) authTwoFAEnable(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuthToken(w, r) {
		return
	}
	pg := s.pg(w)
	if pg == nil {
		return
	}
	enabled, _, err := pg.GetSetting(authTOTPEnabledKey)
	if err != nil {
		writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
		return
	}
	if enabled == "1" {
		writeProductError(w, 403, "totp_already_enabled", "两步验证已启用，如需更换请先关闭", nil)
		return
	}
	pending, ok, err := pg.GetSetting(authTOTPPendingSecretKey)
	if err != nil {
		writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
		return
	}
	if !ok || pending == "" {
		writeProductError(w, 403, "totp_not_setup", "请先生成两步验证密钥", nil)
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := decode(r, &req); err != nil {
		writeProductError(w, 400, "invalid_request", "请求格式错误", nil)
		return
	}
	if !verifyTOTP(pending, req.Code, time.Now()) {
		s.recordAuthAudit(r, "totp_enable", totpAccount, false, "invalid_totp_code")
		writeProductError(w, 401, "invalid_totp_code", "验证码错误或已过期", nil)
		return
	}
	codes, err := generateRecoveryCodes(recoveryCodeCount)
	if err != nil {
		writeProductError(w, 500, "recovery_generate_failed", "生成恢复码失败", nil)
		return
	}
	hashes, err := encodeRecoveryHashes(codes)
	if err != nil {
		writeProductError(w, 500, "recovery_generate_failed", "生成恢复码失败", nil)
		return
	}
	if err := pg.SetSetting(authTOTPSecretKey, pending); err != nil {
		writeProductError(w, 500, "save_failed", "保存失败: "+err.Error(), nil)
		return
	}
	if err := pg.SetSetting(authTOTPRecoveryKey, hashes); err != nil {
		writeProductError(w, 500, "save_failed", "保存失败: "+err.Error(), nil)
		return
	}
	if err := pg.SetSetting(authTOTPEnabledKey, "1"); err != nil {
		writeProductError(w, 500, "save_failed", "保存失败: "+err.Error(), nil)
		return
	}
	_ = pg.SetSetting(authTOTPPendingSecretKey, "")
	s.recordAuthAudit(r, "totp_enable", totpAccount, true, "")
	writeJSON(w, 200, map[string]any{"enabled": true, "recovery_codes": codes})
}

// POST /api/auth/login/2fa — 两步验证第二步：动态码或恢复码换取正式会话 token。
func (s *Server) authLogin2FA(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	ip := loginClientIP(r)
	limiter := s.loginLimiter()
	if ok, retry := limiter.allowed(ip, time.Now()); !ok {
		s.recordAuthAudit(r, "login_2fa", totpAccount, false, "rate_limited")
		writeLoginLocked(w, retry)
		return
	}
	var req struct {
		Challenge    string `json:"challenge"`
		Code         string `json:"code"`
		RecoveryCode string `json:"recovery_code"`
	}
	if err := decode(r, &req); err != nil {
		writeProductError(w, 400, "invalid_request", "请求格式错误", nil)
		return
	}
	if !verifyTwoFAChallenge(req.Challenge, s.jwtKey) {
		s.recordAuthAudit(r, "login_2fa", totpAccount, false, "invalid_challenge")
		writeProductError(w, 401, "invalid_challenge", "登录验证已过期，请重新输入密码", nil)
		return
	}
	enabled, _, err := pg.GetSetting(authTOTPEnabledKey)
	if err != nil {
		writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
		return
	}
	secret, _, err := pg.GetSetting(authTOTPSecretKey)
	if err != nil {
		writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
		return
	}
	if enabled != "1" || secret == "" {
		writeProductError(w, 400, "totp_not_enabled", "两步验证未启用", nil)
		return
	}
	recovery := strings.TrimSpace(req.RecoveryCode)
	code := strings.TrimSpace(req.Code)
	verified := false
	usedRecovery := false
	if recovery != "" {
		raw, _, gerr := pg.GetSetting(authTOTPRecoveryKey)
		if gerr != nil {
			writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
			return
		}
		remaining, matched, cerr := consumeRecoveryCode(raw, recovery)
		if cerr != nil {
			writeProductError(w, 500, "save_failed", "校验恢复码失败", nil)
			return
		}
		if matched {
			if err := pg.SetSetting(authTOTPRecoveryKey, remaining); err != nil {
				writeProductError(w, 500, "save_failed", "保存失败: "+err.Error(), nil)
				return
			}
			verified, usedRecovery = true, true
		}
	} else {
		verified = verifyTOTP(secret, code, time.Now())
	}
	if !verified {
		locked, retry := limiter.recordFailure(ip, time.Now())
		detail, errCode, message := "invalid_totp_code", "invalid_totp_code", "验证码错误或已过期"
		if recovery != "" {
			detail, errCode, message = "invalid_recovery_code", "invalid_recovery_code", "恢复码无效或已使用"
		}
		s.recordAuthAudit(r, "login_2fa", totpAccount, false, detail)
		if locked {
			writeLoginLocked(w, retry)
			return
		}
		writeProductError(w, 401, errCode, message, nil)
		return
	}
	tok, err := signJWT(s.jwtKey)
	if err != nil {
		writeProductError(w, 500, "token_failed", "token 生成失败", nil)
		return
	}
	limiter.reset(ip)
	detail := "totp"
	if usedRecovery {
		detail = "recovery_code"
	}
	s.recordAuthAudit(r, "login_2fa", totpAccount, true, detail)
	writeJSON(w, 200, map[string]any{"token": tok})
}

// POST /api/auth/2fa/disable — 校验管理员密码 + 动态码/恢复码后关闭两步验证。
func (s *Server) authTwoFADisable(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuthToken(w, r) {
		return
	}
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var req struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if err := decode(r, &req); err != nil {
		writeProductError(w, 400, "invalid_request", "请求格式错误", nil)
		return
	}
	enabled, _, err := pg.GetSetting(authTOTPEnabledKey)
	if err != nil {
		writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
		return
	}
	if enabled != "1" {
		writeProductError(w, 400, "totp_not_enabled", "两步验证未启用", nil)
		return
	}
	if !s.verifyAdminPassword(w, pg, req.Password) {
		s.recordAuthAudit(r, "totp_disable", totpAccount, false, "invalid_password")
		return
	}
	matched, usedRecovery, err := verifySecondFactor(pg, req.Code)
	if err != nil {
		writeProductError(w, 500, "save_failed", "校验两步验证失败", nil)
		return
	}
	if !matched {
		s.recordAuthAudit(r, "totp_disable", totpAccount, false, "invalid_totp_code")
		writeProductError(w, 401, "invalid_totp_code", "验证码或恢复码错误", nil)
		return
	}
	if err := pg.SetSetting(authTOTPEnabledKey, ""); err != nil {
		writeProductError(w, 500, "save_failed", "保存失败: "+err.Error(), nil)
		return
	}
	if err := pg.SetSetting(authTOTPSecretKey, ""); err != nil {
		writeProductError(w, 500, "save_failed", "保存失败: "+err.Error(), nil)
		return
	}
	if err := pg.SetSetting(authTOTPRecoveryKey, ""); err != nil {
		writeProductError(w, 500, "save_failed", "保存失败: "+err.Error(), nil)
		return
	}
	_ = pg.SetSetting(authTOTPPendingSecretKey, "")
	detail := "totp"
	if usedRecovery {
		detail = "recovery_code"
	}
	s.recordAuthAudit(r, "totp_disable", totpAccount, true, detail)
	writeJSON(w, 200, map[string]any{"ok": true})
}

// POST /api/auth/2fa/recovery-codes — 校验密码 + 动态码/恢复码后重新生成恢复码。
func (s *Server) authTwoFARegenerateRecovery(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuthToken(w, r) {
		return
	}
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var req struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if err := decode(r, &req); err != nil {
		writeProductError(w, 400, "invalid_request", "请求格式错误", nil)
		return
	}
	enabled, _, err := pg.GetSetting(authTOTPEnabledKey)
	if err != nil {
		writeProductError(w, 503, "data_unavailable", errDataSourceUnavailable, nil)
		return
	}
	if enabled != "1" {
		writeProductError(w, 400, "totp_not_enabled", "两步验证未启用", nil)
		return
	}
	if !s.verifyAdminPassword(w, pg, req.Password) {
		s.recordAuthAudit(r, "totp_recovery_regenerate", totpAccount, false, "invalid_password")
		return
	}
	matched, usedRecovery, err := verifySecondFactor(pg, req.Code)
	if err != nil {
		writeProductError(w, 500, "save_failed", "校验两步验证失败", nil)
		return
	}
	if !matched {
		s.recordAuthAudit(r, "totp_recovery_regenerate", totpAccount, false, "invalid_totp_code")
		writeProductError(w, 401, "invalid_totp_code", "验证码或恢复码错误", nil)
		return
	}
	codes, err := generateRecoveryCodes(recoveryCodeCount)
	if err != nil {
		writeProductError(w, 500, "recovery_generate_failed", "生成恢复码失败", nil)
		return
	}
	hashes, err := encodeRecoveryHashes(codes)
	if err != nil {
		writeProductError(w, 500, "recovery_generate_failed", "生成恢复码失败", nil)
		return
	}
	if err := pg.SetSetting(authTOTPRecoveryKey, hashes); err != nil {
		writeProductError(w, 500, "save_failed", "保存失败: "+err.Error(), nil)
		return
	}
	detail := "totp"
	if usedRecovery {
		detail = "recovery_code"
	}
	s.recordAuthAudit(r, "totp_recovery_regenerate", totpAccount, true, detail)
	writeJSON(w, 200, map[string]any{"recovery_codes": codes})
}

// GET /api/auth/audit?limit=50 — 最近的登录与两步验证审计记录（需已登录）。
func (s *Server) authAudit(w http.ResponseWriter, r *http.Request) {
	if !s.requireAuthToken(w, r) {
		return
	}
	pg := s.pg(w)
	if pg == nil {
		return
	}
	limit := 50
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	if limit > 200 {
		limit = 200
	}
	items, err := pg.ListAuthAudit(limit)
	if err != nil {
		writeProductError(w, 500, "load_failed", "读取登录审计失败", nil)
		return
	}
	writeJSON(w, 200, map[string]any{"items": items})
}
