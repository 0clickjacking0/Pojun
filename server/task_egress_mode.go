package server

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/chu0119/pojun/traffic"
)

// 任务级出口策略（issue #39 只读回执的写入侧）。
//
// ""/inherit：沿用全局 ProxyAddr()（池 → 全局代理 → 直连）
// pool：强制走代理池（即使全局池总开关停用）；池空/全熔断时回退全局，避免静默直连
// direct：强制直连（不注入任何代理）
// proxy：强制走任务配置的单条代理（http/https/socks5）
//
// 与 server/task_egress.go 的关系：那边在装配完成后把实际注入值记成快照，
// 这边提供「由人指定」的入口；两者共用同一份解析结果，互不覆盖。

// normalizeTaskEgressMode 归一化任务级出口模式；未知值退回 inherit。
func normalizeTaskEgressMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "pool":
		return "pool"
	case "direct", "none", "off":
		return "direct"
	case "proxy":
		return "proxy"
	default:
		return "" // inherit
	}
}

// validateTaskEgress 校验 (mode, proxy) 组合是否合法。
func validateTaskEgress(mode, proxy string) (string, string, error) {
	m := normalizeTaskEgressMode(mode)
	p := strings.TrimSpace(proxy)
	switch m {
	case "proxy":
		if p == "" {
			return m, p, errors.New("egress_mode=proxy 需要填写 egress_proxy（http/https/socks5 地址）")
		}
		if _, err := traffic.ValidateProxyURL(p); err != nil {
			return m, p, err
		}
	case "pool", "direct", "":
		p = "" // 这两种模式不使用单代理地址
	}
	return m, p, nil
}

// putTaskEgress 设置/清除某任务的出口策略（运行中任务下一轮生效）。
// Body: {"egress_mode":"inherit|pool|direct|proxy","egress_proxy":"socks5://..."}
func (s *Server) putTaskEgress(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t, ok := s.m.Task(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "task not found")
		return
	}
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var req struct {
		EgressMode  string `json:"egress_mode"`
		EgressProxy string `json:"egress_proxy"`
	}
	if err := decode(r, &req); err != nil {
		writeErr(w, 400, "参数错误: "+err.Error())
		return
	}
	mode, proxy, err := validateTaskEgress(req.EgressMode, req.EgressProxy)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	id64, err := parseTaskID(id)
	if err != nil {
		writeErr(w, 400, "invalid task id")
		return
	}
	if err := pg.SetTaskEgress(id64, mode, proxy); err != nil {
		writeErr(w, 500, "保存出口策略失败: "+err.Error())
		return
	}
	// 同步运行态镜像，保证下一次装配读到最新值（DB 已落，这里只是避免陈旧缓存）。
	t.EgressMode, t.EgressProxy = mode, proxy
	// 出口地址在建 Agent 时烤进 worker 的 HTTP_PROXY，必须重建才对下一次 run 生效。
	s.invalidateTaskAgents()
	log.Printf("[egress] task %s 出口策略已更新 mode=%q proxy=%q", id, mode, maskProxyForLog(proxy))
	writeJSON(w, 200, map[string]any{"ok": true, "egress_mode": mode, "egress_proxy": maskProxyForLog(proxy)})
}

// maskProxyForLog 掩码代理 URL 的 userinfo，避免口令进日志/响应。
func maskProxyForLog(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if i := strings.Index(raw, "://"); i >= 0 {
		rest := raw[i+3:]
		if at := strings.Index(rest, "@"); at >= 0 {
			return raw[:i+3] + "***@" + rest[at+1:]
		}
	}
	return raw
}
