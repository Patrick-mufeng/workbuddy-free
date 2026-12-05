// resource.go 积分余额查询：POST {billingBase}/billing/meter/get-user-resource 的解析与聚合。
//
// 上游按「积分包」逐个返回（Data.Accounts[]，每包 50+ 个字段）：签到包 / 成长计划奖励 /
// 体验版订阅额度 / 各类补偿各有自己的总量、剩余、周期起止与授予来源。本文件把它们
// 聚合成选号用的三个数（remain / total / expiring），同时把逐包明细完整保留给面板。
package upstream

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/linguo2625469/workbuddy2api-panel/internal/auth"
	"github.com/linguo2625469/workbuddy2api-panel/internal/credit"
)

// packageEndLayout 上游包周期起止时间的墙钟格式（UTC+8，与 softRateResetLoc 同口径）。
const packageEndLayout = "2006-01-02 15:04:05"

// resourceEnvelope get-user-resource 响应里聚合所需的全部内容：逐包原始条目。
// 条目先保留原始字节，再分别按「聚合口径」（resourceAccount，严格）与「展示字段」
// （resourcePackageView，宽松）解析——两套字段分开，展示字段的类型变了也不会让
// 余额刷新整体失败。
type resourceEnvelope struct {
	Response struct {
		Data struct {
			Accounts []json.RawMessage `json:"Accounts"`
		} `json:"Data"`
	} `json:"Response"`
}

// resourceAccount 单个包条目里参与聚合的字段。严格类型：解析失败即整个查询失败，
// 与引入逐包明细之前的行为逐字一致。
type resourceAccount struct {
	CapacitySize        int64 `json:"CapacitySize"`
	CapacityRemain      int64 `json:"CapacityRemain"`
	CapacityUsed        int64 `json:"CapacityUsed"`
	CycleCapacitySize   int64 `json:"CycleCapacitySize"`
	CycleCapacityRemain int64 `json:"CycleCapacityRemain"`
	CycleCapacityUsed   int64 `json:"CycleCapacityUsed"`
}

// resourcePackageView 单个包条目里只用于展示的字段。数值一律 json.Number：上游会把
// 数值给成字符串（PackageType 现网就是 "1"），按宽类型读才不至于缺字段；本结构的
// 解析错误被忽略，代价只是对应字段缺省。
type resourcePackageView struct {
	PackageName       string      `json:"PackageName"`
	CycleStartTime    string      `json:"CycleStartTime"` // "2006-01-02 15:04:05"（UTC+8）
	CycleEndTime      string      `json:"CycleEndTime"`
	CreateTime        json.Number `json:"CreateTime"`       // 毫秒时间戳
	DeductionEndTime  json.Number `json:"DeductionEndTime"` // 毫秒时间戳；CycleEndTime 缺失时的截止兜底
	Status            json.Number `json:"Status"`
	AccountAttributes []struct {
		Key   string `json:"Key"`
		Value string `json:"Value"`
	} `json:"AccountAttributes"`
}

// attr 取 AccountAttributes 里某个属性的值（如 grantSource / grantReason）。
func (v resourcePackageView) attr(key string) string {
	for _, a := range v.AccountAttributes {
		if a.Key == key {
			return a.Value
		}
	}
	return ""
}

// resourceTotals Data 层的汇总字段，只透出展示，宽松解析。
type resourceTotals struct {
	Response struct {
		Data struct {
			TotalCount  json.Number `json:"TotalCount"`
			TotalDosage json.Number `json:"TotalDosage"`
		} `json:"Data"`
	} `json:"Response"`
}

// UserResourceSummary 查询账号积分并返回完整明细：聚合值 + 逐包明细 + 上游汇总字段。
//
// remain / total 的口径见 UserResource（逐包按 packageRemainSize 算出后求和）。
// Expiring 是 remain 中「本期截止时刻落在 soon 窗口内」的部分：soon > 0 时把截止
// ≤ now+soon 的包余额计入（pool 据此优先消耗，避免官方活动赠送的奖励积分到期作废）；
// soon ≤ 0 恒为 0（禁用分桶）。
func (c *Client) UserResourceSummary(a *auth.Auth, soon time.Duration) (credit.Summary, error) {
	now := time.Now()
	body := map[string]any{
		"PageNumber":               1,
		"PageSize":                 100,
		"ProductCode":              "p_tcaca",
		"Status":                   []int{0, 3},
		"PackageEndTimeRangeBegin": now.Format(packageEndLayout),
		"PackageEndTimeRangeEnd":   now.Add(365 * 101 * 24 * time.Hour).Format(packageEndLayout),
	}
	data, err := c.billingMeterJSON(a, c.billingMeterPaths(a), http.MethodPost, body)
	if err != nil {
		return credit.Summary{}, err
	}
	var env resourceEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return credit.Summary{}, fmt.Errorf("resource parse: %w", err)
	}
	entries := env.Response.Data.Accounts
	var sum credit.Summary
	pkgs := make([]credit.Package, 0, len(entries))
	for _, raw := range entries {
		var acct resourceAccount
		if err := json.Unmarshal(raw, &acct); err != nil {
			return credit.Summary{}, fmt.Errorf("resource parse: %w", err)
		}
		remain, size := packageRemainSize(acct)
		sum.Remain += remain
		sum.Total += size
		pk := parseResourcePackage(raw, acct, remain, size)
		// 分桶：soon>0、能解析出截止时刻、且截止 ≤ now+soon 的余额计入 expiring。
		if soon > 0 && remain > 0 && !pk.EndTime.IsZero() && !pk.EndTime.After(now.Add(soon)) {
			sum.Expiring += remain
		}
		pkgs = append(pkgs, pk)
	}
	sum.Packages = pkgs
	var totals resourceTotals
	_ = json.Unmarshal(data, &totals)
	if n, err := totals.Response.Data.TotalCount.Int64(); err == nil {
		sum.TotalCount = int(n)
	}
	sum.TotalDosage, _ = totals.Response.Data.TotalDosage.Int64()
	return sum, nil
}

// packageRemainSize 单个包的（剩余, 总量），账号聚合口径的最小单元：周期额度优先
// （CycleCapacitySize > 0，或周期字段有占用），否则取包总额度；剩余负值钳 0，
// 总量不低于剩余（保证百分比不超 100%）。逐包求和即账号的 remain / total。
func packageRemainSize(acct resourceAccount) (remain, size int64) {
	switch {
	case acct.CycleCapacitySize > 0:
		remain, size = acct.CycleCapacityRemain, acct.CycleCapacitySize
	case acct.CycleCapacityRemain > 0 || acct.CycleCapacityUsed > 0:
		remain, size = acct.CycleCapacityRemain, acct.CycleCapacitySize
	default:
		remain, size = acct.CapacityRemain, acct.CapacitySize
	}
	if remain < 0 {
		remain = 0
	}
	if size < remain {
		size = remain
	}
	return remain, size
}

// parseResourcePackage 由原始条目解析出展示用明细。remain/size 由调用方按聚合口径
// 算好传入，保证逐包之和与账号聚合同源。
func parseResourcePackage(raw []byte, acct resourceAccount, remain, size int64) credit.Package {
	pk := credit.Package{Remain: remain, Size: size, Source: credit.SourceOther}
	var v resourcePackageView
	_ = json.Unmarshal(raw, &v) // 展示字段：失败只是缺省，不阻塞余额
	pk.Name = v.PackageName
	pk.Reason = v.attr("grantReason")
	if s := v.attr("grantSource"); s != "" {
		pk.Source = s
	}
	pk.Used = acct.CapacityUsed
	if pk.Used == 0 {
		pk.Used = acct.CycleCapacityUsed
	}
	pk.StartTime = parseResourceTime(v.CycleStartTime)
	pk.EndTime = packageDeadline(v.CycleEndTime, msTime(v.DeductionEndTime))
	pk.CreateTime = msTime(v.CreateTime)
	if n, err := v.Status.Int64(); err == nil {
		pk.Status = int(n)
	}
	pk.Raw = sanitizePackageRaw(raw)
	return pk
}

// parseResourceTime 解析上游墙钟串；空串或格式不符返回零值。
func parseResourceTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	t, err := time.ParseInLocation(packageEndLayout, s, softRateResetLoc)
	if err != nil {
		return time.Time{}
	}
	return t
}

// msTime 毫秒时间戳 → time.Time；缺失或非法返回零值。
func msTime(n json.Number) time.Time {
	ms, err := n.Int64()
	if err != nil || ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

// packageDeadline 包的本期截止时刻：优先 CycleEndTime，缺失或解析不了时回落
// DeductionEndTime。
//
// 注意不是 ExpiredTime——那是已失效包的失效时刻，生效中的包该字段为空。也不是
// PackageEndTime：那个名字只出现在请求参数里（PackageEndTimeRangeBegin/End），响应中
// 并不存在。此前快过期分桶读的正是 PackageEndTime，现网 expiring 因此恒为 0。
func packageDeadline(cycleEnd string, fallback time.Time) time.Time {
	if t := parseResourceTime(cycleEnd); !t.IsZero() {
		return t
	}
	return fallback
}

// sanitizePackageRaw 产出条目的原始字段全集，供面板「全部字段」展示。
//
// 只脱去账号主体标识：AccountId / Uin 整个剔除，AccountAttributes 里键名含 Uin 的属性值
// 打码——它们对看板没有信息量（同账号所有包同值），属账号标识而非积分数据。
// 解析不了就不带 Raw：明细展示降级，不影响余额聚合。
func sanitizePackageRaw(raw json.RawMessage) json.RawMessage {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber() // 保留大整数的原始字面量（走 float64 会丢精度）
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil
	}
	delete(m, "AccountId")
	delete(m, "Uin")
	if attrs, ok := m["AccountAttributes"].([]any); ok {
		for _, item := range attrs {
			kv, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if k, _ := kv["Key"].(string); strings.Contains(strings.ToLower(k), "uin") {
				kv["Value"] = "***"
			}
		}
	}
	out, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	return out
}
