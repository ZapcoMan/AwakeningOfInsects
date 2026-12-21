package server

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// 登录失败限速与锁定：内存中的固定窗口计数，单管理员部署足够。
// 连续失败 maxLoginFailures 次后锁定 lockout，成功登录或锁定到期后清空。
const (
	maxLoginFailures   = 5
	loginFailureWindow = 15 * time.Minute
	loginLockout       = 15 * time.Minute
	// 限速表条目上限，避免大量伪造来源把内存撑爆。
	maxLoginLimiterEntries = 10000
)

type loginLimitEntry struct {
	failures    int
	windowStart time.Time
	lockedUntil time.Time
}

type loginRateLimiter struct {
	mu          sync.Mutex
	entries     map[string]*loginLimitEntry
	maxFailures int
	window      time.Duration
	lockout     time.Duration
}

func newLoginRateLimiter(maxFailures int, window, lockout time.Duration) *loginRateLimiter {
	if maxFailures <= 0 {
		maxFailures = maxLoginFailures
	}
	if window <= 0 {
		window = loginFailureWindow
	}
	if lockout <= 0 {
		lockout = loginLockout
	}
	return &loginRateLimiter{
		entries:     make(map[string]*loginLimitEntry),
		maxFailures: maxFailures,
		window:      window,
		lockout:     lockout,
	}
}

// allowed 报告 key 当前是否允许尝试登录；被锁定时同时返回剩余等待时间。
func (l *loginRateLimiter) allowed(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	e, ok := l.entries[key]
	if !ok {
		return true, 0
	}
	if now.Before(e.lockedUntil) {
		return false, e.lockedUntil.Sub(now)
	}
	// 锁定已到期，或失败窗口已过期：清掉旧状态，重新给满额尝试机会。
	if !e.lockedUntil.IsZero() || now.Sub(e.windowStart) >= l.window {
		delete(l.entries, key)
	}
	return true, 0
}

// recordFailure 记录一次失败（密码错误或动态码错误），返回是否已达到锁定阈值。
func (l *loginRateLimiter) recordFailure(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.entries) >= maxLoginLimiterEntries {
		l.pruneLocked(now)
	}
	e, ok := l.entries[key]
	if !ok {
		e = &loginLimitEntry{windowStart: now}
		l.entries[key] = e
	}
	if now.Before(e.lockedUntil) {
		return true, e.lockedUntil.Sub(now)
	}
	if !e.lockedUntil.IsZero() || now.Sub(e.windowStart) >= l.window {
		e.failures = 0
		e.windowStart = now
		e.lockedUntil = time.Time{}
	}
	e.failures++
	if e.failures >= l.maxFailures {
		e.lockedUntil = now.Add(l.lockout)
		e.failures = 0
		e.windowStart = now
		return true, l.lockout
	}
	return false, 0
}

// reset 清除某个来源的失败计数（登录成功后调用）。
func (l *loginRateLimiter) reset(key string) {
	l.mu.Lock()
	delete(l.entries, key)
	l.mu.Unlock()
}

// pruneLocked 在表满时清理已过期条目；调用方需持有 l.mu。
func (l *loginRateLimiter) pruneLocked(now time.Time) {
	for k, e := range l.entries {
		if now.Before(e.lockedUntil) {
			continue
		}
		if !e.lockedUntil.IsZero() || now.Sub(e.windowStart) >= l.window {
			delete(l.entries, k)
		}
	}
}

// loginClientIP 返回限速使用的来源地址。默认取 TCP 对端地址，不盲信可伪造的
// X-Forwarded-For；仅当对端是回环或私有地址（反向代理 / 容器网络）时才取
// X-Forwarded-For 最左侧的合法 IP，避免反代部署下把所有来源都算到代理头上。
func loginClientIP(r *http.Request) string {
	peer := r.RemoteAddr
	if host, _, err := net.SplitHostPort(peer); err == nil {
		peer = host
	}
	peer = strings.Trim(peer, "[]")
	if addr, err := netip.ParseAddr(peer); err == nil && (addr.IsLoopback() || addr.IsPrivate()) {
		for _, value := range r.Header.Values("X-Forwarded-For") {
			for _, part := range strings.Split(value, ",") {
				candidate := strings.TrimSpace(part)
				if candidate == "" {
					continue
				}
				if a, perr := netip.ParseAddr(candidate); perr == nil {
					return a.String()
				}
			}
		}
	}
	if peer == "" {
		return "unknown"
	}
	return peer
}
