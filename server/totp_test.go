package server

import (
	"encoding/base32"
	"regexp"
	"strings"
	"testing"
	"time"
)

// RFC 6238 附录 B 的 SHA1 测试向量：密钥为 ASCII "12345678901234567890"。
func rfcSecret(t *testing.T) string {
	t.Helper()
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString([]byte("12345678901234567890"))
}

func TestHOTPHotpRFC4226Vectors(t *testing.T) {
	key := []byte("12345678901234567890")
	want := []string{
		"755224", "287082", "359152", "969429", "338314",
		"254676", "287922", "162583", "399871", "520489",
	}
	for counter, expected := range want {
		if got := hotpCode(key, uint64(counter), 6); got != expected {
			t.Fatalf("hotp counter=%d got=%s want=%s", counter, got, expected)
		}
	}
}

func TestTOTPRFC6238Vectors(t *testing.T) {
	secret := rfcSecret(t)
	cases := []struct {
		unix int64
		want string
	}{
		{59, "94287082"},
		{1111111109, "07081804"},
		{1111111111, "14050471"},
		{1234567890, "89005924"},
		{2000000000, "69279037"},
		{20000000000, "65353130"},
	}
	key, err := totpKey(secret)
	if err != nil {
		t.Fatalf("decode secret: %v", err)
	}
	for _, tc := range cases {
		counter := uint64(tc.unix / int64(totpPeriod))
		if got := hotpCode(key, counter, 8); got != tc.want {
			t.Fatalf("unix=%d got=%s want=%s", tc.unix, got, tc.want)
		}
	}
	// 6 位模式：unix=59 对应 287082（8 位向量的后 6 位）。
	code, err := totpCodeAt(secret, time.Unix(59, 0))
	if err != nil {
		t.Fatalf("totpCodeAt: %v", err)
	}
	if code != "287082" {
		t.Fatalf("6-digit code at unix=59 got=%s want=287082", code)
	}
}

func TestVerifyTOTPWindowAndInputs(t *testing.T) {
	secret, err := generateTOTPSecret()
	if err != nil {
		t.Fatalf("generateTOTPSecret: %v", err)
	}
	now := time.Unix(1_800_000_000, 0)
	code, err := totpCodeAt(secret, now)
	if err != nil {
		t.Fatalf("totpCodeAt: %v", err)
	}
	if !verifyTOTP(secret, code, now) {
		t.Fatal("current step code must verify")
	}
	// ±1 个时间步仍有效，±2 个时间步无效。
	for _, offset := range []time.Duration{-totpPeriod, totpPeriod} {
		other, _ := totpCodeAt(secret, now.Add(offset*time.Second))
		if !verifyTOTP(secret, other, now) {
			t.Fatalf("code at offset %v must verify within skew window", offset)
		}
	}
	for _, offset := range []time.Duration{-2 * totpPeriod, 2 * totpPeriod} {
		other, _ := totpCodeAt(secret, now.Add(offset*time.Second))
		if verifyTOTP(secret, other, now) {
			t.Fatalf("code at offset %v must be rejected outside skew window", offset)
		}
	}
	// 格式非法、空密钥一律拒绝。
	for _, bad := range []string{"", "12345", "1234567", "abcdef", "12 345", "１２３４５６"} {
		if verifyTOTP(secret, bad, now) {
			t.Fatalf("malformed code %q must be rejected", bad)
		}
	}
	if verifyTOTP("", code, now) {
		t.Fatal("empty secret must be rejected")
	}
	if verifyTOTP("not-base32!!!", code, now) {
		t.Fatal("invalid secret must be rejected")
	}
}

func TestTOTPSecretGenerationAndURI(t *testing.T) {
	a, err := generateTOTPSecret()
	if err != nil {
		t.Fatalf("generate a: %v", err)
	}
	b, err := generateTOTPSecret()
	if err != nil {
		t.Fatalf("generate b: %v", err)
	}
	if a == b {
		t.Fatal("two generated secrets must differ")
	}
	if _, err := totpKey(a); err != nil {
		t.Fatalf("generated secret must decode: %v", err)
	}
	if len(a) != 32 {
		t.Fatalf("20-byte base32 secret length got=%d want=32", len(a))
	}
	uri := otpauthURI(a)
	for _, want := range []string{
		"otpauth://totp/", "secret=" + a, "issuer=AwakeningOfInsects", "algorithm=SHA1", "digits=6", "period=30",
	} {
		if !strings.Contains(uri, want) {
			t.Fatalf("otpauth uri %q missing %q", uri, want)
		}
	}
}

func TestRecoveryCodesGenerateHashAndConsume(t *testing.T) {
	codes, err := generateRecoveryCodes(recoveryCodeCount)
	if err != nil {
		t.Fatalf("generateRecoveryCodes: %v", err)
	}
	if len(codes) != recoveryCodeCount {
		t.Fatalf("codes len=%d want=%d", len(codes), recoveryCodeCount)
	}
	shape := regexp.MustCompile(`^[ABCDEFGHJKMNPQRSTUVWXYZ23456789]{5}-[ABCDEFGHJKMNPQRSTUVWXYZ23456789]{5}$`)
	seen := map[string]bool{}
	for _, c := range codes {
		if !shape.MatchString(c) {
			t.Fatalf("recovery code %q does not match expected format", c)
		}
		if seen[c] {
			t.Fatalf("duplicate recovery code %q", c)
		}
		seen[c] = true
	}
	raw, err := encodeRecoveryHashes(codes)
	if err != nil {
		t.Fatalf("encodeRecoveryHashes: %v", err)
	}
	if remainingRecoveryCodes(raw) != recoveryCodeCount {
		t.Fatalf("remaining=%d want=%d", remainingRecoveryCodes(raw), recoveryCodeCount)
	}
	// 输入忽略大小写与分隔符。
	target := codes[3]
	loose := strings.ToLower(strings.ReplaceAll(target, "-", " "))
	rest, matched, err := consumeRecoveryCode(raw, loose)
	if err != nil || !matched {
		t.Fatalf("consume matched=%v err=%v", matched, err)
	}
	if remainingRecoveryCodes(rest) != recoveryCodeCount-1 {
		t.Fatalf("remaining after consume=%d want=%d", remainingRecoveryCodes(rest), recoveryCodeCount-1)
	}
	// 恢复码一次性：同一个码再次使用必须失败。
	if _, again, err := consumeRecoveryCode(rest, target); err != nil || again {
		t.Fatalf("reused recovery code must not match: matched=%v err=%v", again, err)
	}
	// 不存在的码不改变剩余列表。
	unchanged, matched, err := consumeRecoveryCode(rest, "AAAAA-BBBBB")
	if err != nil || matched || unchanged != rest {
		t.Fatalf("unknown code matched=%v changed=%v err=%v", matched, unchanged != rest, err)
	}
	if _, matched, _ := consumeRecoveryCode(rest, "   "); matched {
		t.Fatal("blank code must not match")
	}
	if remainingRecoveryCodes("") != 0 {
		t.Fatal("empty store must report zero remaining codes")
	}
	if _, _, err := consumeRecoveryCode("{bad json", target); err == nil {
		t.Fatal("malformed stored recovery hashes must return an error")
	}
}
