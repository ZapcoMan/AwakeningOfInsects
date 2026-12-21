package server

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestLoginRateLimiterLocksAfterMaxFailures(t *testing.T) {
	l := newLoginRateLimiter(3, 10*time.Minute, 5*time.Minute)
	now := time.Unix(1_800_000_000, 0)
	if ok, _ := l.allowed("1.2.3.4", now); !ok {
		t.Fatal("fresh source must be allowed")
	}
	for i := 0; i < 2; i++ {
		if locked, _ := l.recordFailure("1.2.3.4", now); locked {
			t.Fatalf("failure %d must not lock before threshold", i+1)
		}
		if ok, _ := l.allowed("1.2.3.4", now); !ok {
			t.Fatalf("failure %d must not block before threshold", i+1)
		}
	}
	locked, retry := l.recordFailure("1.2.3.4", now)
	if !locked || retry != 5*time.Minute {
		t.Fatalf("third failure locked=%v retry=%v want locked with 5m", locked, retry)
	}
	if ok, wait := l.allowed("1.2.3.4", now.Add(time.Minute)); ok || wait != 4*time.Minute {
		t.Fatalf("during lock allowed=%v wait=%v want false/4m", ok, wait)
	}
	// 其他来源不受影响。
	if ok, _ := l.allowed("5.6.7.8", now); !ok {
		t.Fatal("other source must not be affected by lock")
	}
	// 锁定到期后恢复尝试机会，且重新从零计数。
	after := now.Add(5 * time.Minute)
	if ok, _ := l.allowed("1.2.3.4", after); !ok {
		t.Fatal("source must be allowed after lockout expires")
	}
	if locked, _ := l.recordFailure("1.2.3.4", after); locked {
		t.Fatal("failure after lockout expiry must start a fresh count")
	}
}

func TestLoginRateLimiterWindowExpiresAndReset(t *testing.T) {
	l := newLoginRateLimiter(3, 10*time.Minute, 5*time.Minute)
	now := time.Unix(1_800_000_000, 0)
	for i := 0; i < 2; i++ {
		l.recordFailure("k", now)
	}
	// 窗口过期后旧失败计数归零，再失败两次不会触发锁定。
	later := now.Add(10 * time.Minute)
	for i := 0; i < 2; i++ {
		if locked, _ := l.recordFailure("k", later); locked {
			t.Fatalf("failure %d in new window must not lock", i+1)
		}
	}
	// reset 清空失败计数。
	l.reset("k")
	for i := 0; i < 2; i++ {
		if locked, _ := l.recordFailure("k", later); locked {
			t.Fatalf("failure %d after reset must not lock", i+1)
		}
	}
}

func TestLoginClientIP(t *testing.T) {
	cases := []struct {
		name       string
		remoteAddr string
		xff        string
		want       string
	}{
		{"公网直连不信任 XFF", "203.0.113.9:4567", "198.51.100.7", "203.0.113.9"},
		{"回环对端取 XFF 最左合法 IP", "127.0.0.1:8080", "198.51.100.7, 10.0.0.1", "198.51.100.7"},
		{"私有对端（容器/反代）取 XFF", "172.17.0.2:54321", "198.51.100.7", "198.51.100.7"},
		{"IPv6 回环对端取 XFF", "[::1]:9000", "2001:db8::5", "2001:db8::5"},
		{"私有对端无 XFF 用对端地址", "10.0.0.8:1234", "", "10.0.0.8"},
		{"非法 XFF 跳过", "127.0.0.1:1000", "not-an-ip, 198.51.100.8", "198.51.100.8"},
		{"空地址兜底", "", "", "unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/api/auth/login", nil)
			r.RemoteAddr = tc.remoteAddr
			if tc.xff != "" {
				r.Header.Set("X-Forwarded-For", tc.xff)
			}
			if got := loginClientIP(r); got != tc.want {
				t.Fatalf("loginClientIP=%q want=%q", got, tc.want)
			}
		})
	}
}
