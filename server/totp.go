package server

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// TOTP（RFC 6238）与恢复码的纯函数实现：不依赖第三方库，方便单测直接覆盖。
const (
	totpDigits      = 6
	totpPeriod      = 30
	totpSecretBytes = 20
	// 允许前后各一个时间步，容忍客户端与服务器之间最多约 30 秒的时钟偏移。
	totpSkewSteps = 1

	totpIssuer  = "AwakeningOfInsects"
	totpAccount = "惊蛰"

	// 恢复码：一次性使用，每个码 10 位、分两段展示（XXXXX-XXXXX）。
	// 字母表去掉 0/O/1/I/L 等容易抄错的字符，只剩 32 个符号，随机取字符时无需拒绝采样。
	recoveryCodeCount    = 10
	recoveryCodeLength   = 10
	recoveryCodeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
)

var (
	errInvalidTOTPSecret = errors.New("invalid totp secret")
	totpBase32           = base32.StdEncoding.WithPadding(base32.NoPadding)
)

// generateTOTPSecret 生成 160 位随机密钥并编码为 base32（无填充）。
func generateTOTPSecret() (string, error) {
	raw := make([]byte, totpSecretBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("generate totp secret: %w", err)
	}
	return totpBase32.EncodeToString(raw), nil
}

// normalizeTOTPSecret 统一去空格并转大写，兼容用户从二维码/密钥串复制来的格式差异。
func normalizeTOTPSecret(secret string) string {
	s := strings.ToUpper(strings.TrimSpace(secret))
	return strings.ReplaceAll(s, " ", "")
}

// totpKey 解码 base32 密钥；空串或非法编码返回 error。
func totpKey(secret string) ([]byte, error) {
	s := normalizeTOTPSecret(secret)
	if s == "" {
		return nil, errInvalidTOTPSecret
	}
	key, err := totpBase32.DecodeString(s)
	if err != nil || len(key) == 0 {
		return nil, errInvalidTOTPSecret
	}
	return key, nil
}

// hotpCode 按 RFC 4226 从计数器生成指定位数的动态码。
func hotpCode(key []byte, counter uint64, digits int) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := uint32(sum[offset]&0x7f)<<24 |
		uint32(sum[offset+1])<<16 |
		uint32(sum[offset+2])<<8 |
		uint32(sum[offset+3])
	mod := uint32(1)
	for i := 0; i < digits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", digits, value%mod)
}

// totpCodeAt 返回密钥在给定时间对应的 6 位动态码。
func totpCodeAt(secret string, t time.Time) (string, error) {
	key, err := totpKey(secret)
	if err != nil {
		return "", err
	}
	counter := uint64(0)
	if unix := t.Unix(); unix > 0 {
		counter = uint64(unix / int64(totpPeriod))
	}
	return hotpCode(key, counter, totpDigits), nil
}

// verifyTOTP 校验 6 位动态码，允许 ±totpSkewSteps 个时间步的时钟偏移。
func verifyTOTP(secret, code string, now time.Time) bool {
	code = strings.TrimSpace(code)
	if len(code) != totpDigits {
		return false
	}
	for i := 0; i < len(code); i++ {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
	}
	if _, err := totpKey(secret); err != nil {
		return false
	}
	for step := -totpSkewSteps; step <= totpSkewSteps; step++ {
		want, err := totpCodeAt(secret, now.Add(time.Duration(step*totpPeriod)*time.Second))
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return true
		}
	}
	return false
}

// otpauthURI 构造验证器 App 可识别的 otpauth:// URI（供二维码与手动添加使用）。
func otpauthURI(secret string) string {
	q := url.Values{}
	q.Set("secret", normalizeTOTPSecret(secret))
	q.Set("issuer", totpIssuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", strconv.Itoa(totpDigits))
	q.Set("period", strconv.Itoa(totpPeriod))
	label := url.PathEscape(totpIssuer + ":" + totpAccount)
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// generateRecoveryCodes 生成一批不重复的一次性恢复码（XXXXX-XXXXX）。
func generateRecoveryCodes(count int) ([]string, error) {
	if count <= 0 {
		return nil, fmt.Errorf("invalid recovery code count %d", count)
	}
	codes := make([]string, 0, count)
	seen := make(map[string]struct{}, count)
	for len(codes) < count {
		buf := make([]byte, recoveryCodeLength)
		for i := range buf {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(recoveryCodeAlphabet))))
			if err != nil {
				return nil, fmt.Errorf("generate recovery code: %w", err)
			}
			buf[i] = recoveryCodeAlphabet[n.Int64()]
		}
		code := string(buf[:5]) + "-" + string(buf[5:])
		if _, dup := seen[code]; dup {
			continue
		}
		seen[code] = struct{}{}
		codes = append(codes, code)
	}
	return codes, nil
}

// normalizeRecoveryCode 忽略分隔符与大小写，用户可以带或不带连字符输入。
func normalizeRecoveryCode(code string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(code)) {
		if r == '-' || r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// hashRecoveryCode 只保存恢复码的 SHA-256 十六进制摘要，明文只在生成时展示一次。
func hashRecoveryCode(code string) string {
	sum := sha256.Sum256([]byte(normalizeRecoveryCode(code)))
	return hex.EncodeToString(sum[:])
}

// encodeRecoveryHashes 把恢复码明文列表编码为 JSON 摘要列表。
func encodeRecoveryHashes(codes []string) (string, error) {
	hashes := make([]string, 0, len(codes))
	for _, c := range codes {
		hashes = append(hashes, hashRecoveryCode(c))
	}
	raw, err := json.Marshal(hashes)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// decodeRecoveryHashes 解析已保存的 JSON 摘要列表；空串视为没有可用恢复码。
func decodeRecoveryHashes(raw string) ([]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var hashes []string
	if err := json.Unmarshal([]byte(raw), &hashes); err != nil {
		return nil, err
	}
	return hashes, nil
}

// consumeRecoveryCode 校验并消耗一个恢复码，返回更新后的摘要列表 JSON。
// 成功时 matched=true 且该码已从剩余列表中移除（一次性）。
func consumeRecoveryCode(raw, code string) (remaining string, matched bool, err error) {
	normalized := normalizeRecoveryCode(code)
	if normalized == "" {
		return raw, false, nil
	}
	hashes, err := decodeRecoveryHashes(raw)
	if err != nil {
		return raw, false, err
	}
	target := hashRecoveryCode(normalized)
	for i, h := range hashes {
		if subtle.ConstantTimeCompare([]byte(h), []byte(target)) != 1 {
			continue
		}
		rest := make([]string, 0, len(hashes)-1)
		rest = append(rest, hashes[:i]...)
		rest = append(rest, hashes[i+1:]...)
		encoded, merr := json.Marshal(rest)
		if merr != nil {
			return raw, false, merr
		}
		return string(encoded), true, nil
	}
	return raw, false, nil
}

// remainingRecoveryCodes 统计还剩余多少个未使用的恢复码。
func remainingRecoveryCodes(raw string) int {
	hashes, err := decodeRecoveryHashes(raw)
	if err != nil {
		return 0
	}
	return len(hashes)
}
