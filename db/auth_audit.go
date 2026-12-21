package db

import "time"

// authAuditKeep 是登录审计表的保留上限：插入新记录后裁掉更早的行，避免无限增长。
// 与 MCP 审计一致采用「插入后按 id 裁剪」，不依赖定时任务。
const authAuditKeep = 5000

// AuthAuditEntry 是一条管理员登录/认证相关审计记录。
type AuthAuditEntry struct {
	ID        int64     `json:"id"`
	Event     string    `json:"event"`
	Username  string    `json:"username"`
	RemoteIP  string    `json:"remote_ip"`
	UserAgent string    `json:"user_agent"`
	Success   bool      `json:"success"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

// InsertAuthAudit 追加一条认证审计并裁剪超出保留上限的旧记录。
func (d *DB) InsertAuthAudit(e AuthAuditEntry) error {
	var id int64
	if err := d.QueryRow(`
INSERT INTO auth_audit_log(event, username, remote_ip, user_agent, success, detail)
VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		e.Event, e.Username, e.RemoteIP, e.UserAgent, e.Success, e.Detail).Scan(&id); err != nil {
		return err
	}
	_, err := d.Exec(`DELETE FROM auth_audit_log WHERE id <= $1`, id-authAuditKeep)
	return err
}

// ListAuthAudit 返回最新的认证审计记录（按 id 倒序），limit 默认/上限为 500。
func (d *DB) ListAuthAudit(limit int) ([]AuthAuditEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := d.Query(`
SELECT id, event, username, remote_ip, user_agent, success, detail, created_at
FROM auth_audit_log ORDER BY id DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AuthAuditEntry{}
	for rows.Next() {
		var e AuthAuditEntry
		if err := rows.Scan(&e.ID, &e.Event, &e.Username, &e.RemoteIP, &e.UserAgent, &e.Success, &e.Detail, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
