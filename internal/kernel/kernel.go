package kernel

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/cedar2025/xboard-node/internal/model"
	"golang.org/x/time/rate"
)

type Capabilities struct {
	PerUserSpeedLimit    bool
	DeviceLimit          bool
	BuiltInTrafficStats  bool
	AliveIPTracking      bool
	ForceCloseConnection bool
	ForceCloseUser       bool
}

// TLSCert 保存 PEM 编码的证书和私钥内容。
// 所有证书模式最终都会归一为 PEM，内核无需关心文件路径。
type TLSCert struct {
	CertPEM []byte
	KeyPEM  []byte
}

// HasCert 判断证书和私钥是否都已准备好。
func (t TLSCert) HasCert() bool {
	return len(t.CertPEM) > 0 && len(t.KeyPEM) > 0
}

// Kernel 是 sing-box 内核适配接口。
// 接口按生命周期、用户管理和观测数据分组；AddUsers/RemoveUsers
// 应尽量原子生效，避免重启监听端口或断开现有连接。
type Kernel interface {
	// ─── 身份信息 ───────────────────────────────────────────────────────
	// Name 返回内核标识。
	Name() string
	// Protocols 返回当前内核支持的协议。
	Protocols() []string
	// Capabilities 返回当前内核明确支持的运行能力。
	Capabilities() Capabilities

	// ─── 生命周期 ──────────────────────────────────────────────────────
	// Start 使用节点配置和初始用户集启动内核。
	// 若内核已经运行，Start 会先停止旧实例。
	Start(nodeConfig *model.NodeSpec, users []model.UserSpec, tls TLSCert) error
	// Stop 停止内核。
	Stop()
	// IsRunning 返回内核是否正在运行。
	IsRunning() bool
	// Reload 重新生成配置并应用到内核，端口、协议或 TLS 变化时使用。
	Reload(nodeConfig *model.NodeSpec, users []model.UserSpec, tls TLSCert) error

	// ─── 用户管理 ───────────────────────────────────────────────────────
	// AddUsers 向运行中的内核追加用户。
	AddUsers(users []model.UserSpec) (added int, err error)
	// RemoveUsers 从运行中的内核移除用户。
	RemoveUsers(users []model.UserSpec) (removed int, err error)
	// UpdateUsers 原子替换完整用户集合。
	UpdateUsers(users []model.UserSpec) (added, removed int, err error)

	// ─── 观测数据 ──────────────────────────────────────────────────────
	// GetUserTraffic 返回用户流量、在线 IP 集合和当前连接数。
	GetUserTraffic(ctx context.Context) (traffic map[int][2]int64, aliveIPs map[int]map[string]bool, connCount int, err error)
	// CloseConnection 关闭指定连接。
	CloseConnection(ctx context.Context, connID string) error
	// CloseUserConnections 关闭指定用户的所有连接。
	CloseUserConnections(ctx context.Context, uuid string) error
	// SetSpeedLimitFunc 设置按用户限速的查询函数。
	SetSpeedLimitFunc(fn func(uuid string) *rate.Limiter)
	// SetDeviceLimitFunc 设置按用户设备限制的查询函数。
	SetDeviceLimitFunc(fn func(uuid string) (int, bool))
	// UpdateGlobalDevices 更新面板汇总的全局设备状态。
	UpdateGlobalDevices(users map[int][]string)
	// ClearGlobalDevices 清空全局设备状态。
	ClearGlobalDevices()
}

func ComputeHash(nc *model.NodeSpec, users []model.UserSpec) string {
	h := sha256.New()
	configData, _ := json.Marshal(nc)
	h.Write(configData)
	sorted := make([]model.UserSpec, len(users))
	copy(sorted, users)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
	for _, u := range sorted {
		fmt.Fprintf(h, "%d:%s,", u.ID, u.UUID)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func UserDiff(oldUsers, newUsers []model.UserSpec) (toAdd, toRemove []model.UserSpec) {
	oldMap := make(map[int]model.UserSpec, len(oldUsers))
	for _, u := range oldUsers {
		oldMap[u.ID] = u
	}
	newMap := make(map[int]model.UserSpec, len(newUsers))
	for _, u := range newUsers {
		newMap[u.ID] = u
	}

	for _, u := range newUsers {
		old, exists := oldMap[u.ID]
		if !exists || old.UUID != u.UUID {
			toAdd = append(toAdd, u)
		}
	}
	for _, u := range oldUsers {
		if _, exists := newMap[u.ID]; !exists {
			toRemove = append(toRemove, u)
		}
	}
	return
}
