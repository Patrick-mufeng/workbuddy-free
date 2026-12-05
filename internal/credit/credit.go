// Package credit 积分明细的中立数据模型：upstream（解析上游 get-user-resource 响应）
// 与 pool（保存最近一次刷新结果）共用，面板经 JSON 原样透出。只含展示与聚合所需的
// 数据，不含任何凭证。
package credit

import (
	"encoding/json"
	"time"
)

// SourceOther 包没有 grantSource 属性（如体验版 / Free Plan 这类订阅额度）时的来源占位。
const SourceOther = "other"

// Package 单个积分包（上游 Data.Accounts[] 的一个条目）。
//
// 常用字段强类型化，供聚合、排序与列表展示；Raw 保留该条目上游原始字段的全集
// （仅脱去账号主体标识，见 upstream.sanitizePackageRaw），供面板「全部字段」展示——
// 上游每包 50+ 个字段且随活动增减，逐个强类型化既冗长又总会滞后。
type Package struct {
	Name       string          `json:"name"`                 // PackageName
	Source     string          `json:"source"`               // AccountAttributes[grantSource]（daily_checkin / growth_travel / …）；无则 other
	Reason     string          `json:"reason,omitempty"`     // AccountAttributes[grantReason]（「Buddy 加油站签到」等人类可读文案）
	Size       int64           `json:"size"`                 // 包总量
	Remain     int64           `json:"remain"`               // 剩余（与账号聚合同一口径；负值钳 0）
	Used       int64           `json:"used"`                 // 已用
	StartTime  time.Time       `json:"start_at,omitempty"`   // 本周期起点 CycleStartTime
	EndTime    time.Time       `json:"end_at,omitempty"`     // 本周期截止 CycleEndTime：本期剩余在此清零；零值 = 上游未给/解析失败
	CreateTime time.Time       `json:"created_at,omitempty"` // 发放时刻 CreateTime
	Status     int             `json:"status"`               // 上游 Status（实测 0 = 生效中，3 = 已耗尽/失效）
	Raw        json.RawMessage `json:"raw,omitempty"`        // 上游原始条目（脱敏、压缩）；只有单号明细接口携带
}

// Detail 一次余额查询的展示侧明细：逐包明细 + 上游 Data 层的汇总字段。
type Detail struct {
	Packages []Package `json:"packages,omitempty"`
	// TotalCount 上游返回的包条数；TotalDosage 上游口径的当前可用总量。二者只透出展示，
	// 不参与聚合——聚合以逐包求和为准，与选号用的 credits 同源。
	TotalCount  int   `json:"total_count,omitempty"`
	TotalDosage int64 `json:"total_dosage,omitempty"`
}

// Summary 一次余额查询（get-user-resource）的完整结果。
type Summary struct {
	Remain   int64 // 账号剩余 = Σ Package.Remain
	Total    int64 // 账号总额 = Σ Package.Size
	Expiring int64 // Remain 中「本期截止落在快过期窗口内」的部分
	Detail
}
