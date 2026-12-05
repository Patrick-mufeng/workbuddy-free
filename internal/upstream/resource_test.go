package upstream

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/linguo2625469/workbuddy2api-panel/internal/auth"
)

// resourceStub 构造只应答 get-user-resource 的客户端。
func resourceStub(body string) *Client {
	return testClient(func(r *http.Request) (*http.Response, error) {
		if !strings.HasSuffix(r.URL.Path, "/billing/meter/get-user-resource") {
			return nil, errors.New("wrong path: " + r.URL.Path)
		}
		return jsonResp(http.StatusOK, body), nil
	})
}

// upstreamWallClock 按上游墙钟格式（UTC+8）输出一个时刻。
func upstreamWallClock(t time.Time) string { return t.In(SoftRateResetLoc()).Format(packageEndLayout) }

// resourceBody 三个包的 get-user-resource 响应，返回响应体与包 a 的截止时刻：
//   - a：签到包，还有 100，2 天后截止（落在 7 天窗口内）；
//   - b：成长奖励，已耗尽（Status 3），5 天后截止——没有剩余，不该计入 expiring；
//   - c：补偿包，没有 CycleEndTime，截止只能回落 DeductionEndTime（20 天后）。
//
// 外加账号标识（AccountId / Uin / payerUin）与一个超出 float64 精度的大整数。
func resourceBody() (string, time.Time) {
	now := time.Now()
	endA := now.Add(2 * 24 * time.Hour)
	return `{"code":0,"data":{"Response":{"Data":{"TotalCount":3,"TotalDosage":100,"Accounts":[
		{"AccountId":100000000000000001,"Uin":"100000000001","PackageName":"CodeBuddy个人版国内运营裂变包",
		 "DealName":"deal-20261105-000001","Region":"ap-others","PackageType":"1",
		 "CapacitySize":100,"CapacityRemain":100,"CapacityUsed":0,
		 "CycleCapacitySize":100,"CycleCapacityRemain":100,"CycleCapacityUsed":null,
		 "CycleStartTime":"` + upstreamWallClock(now.Add(-28*24*time.Hour)) + `","CycleEndTime":"` + upstreamWallClock(endA) + `",
		 "CreateTime":1700000000000,"DeductionEndTime":1800000000000,"Status":0,
		 "AccountAttributes":[{"Key":"grantSource","Value":"daily_checkin","Type":3},{"Key":"payerType","Value":"0","Type":5},{"Key":"payerUin","Value":"100000000001","Type":5},{"Key":"grantReason","Value":"Buddy 加油站签到","Type":0}]},
		{"AccountId":100000000000000001,"Uin":"100000000001","PackageName":"CodeBuddy个人版国内运营裂变包",
		 "CapacitySize":7,"CapacityRemain":0,"CapacityUsed":7,
		 "CycleCapacitySize":7,"CycleCapacityRemain":0,"CycleCapacityUsed":7,
		 "CycleEndTime":"` + upstreamWallClock(now.Add(5*24*time.Hour)) + `","Status":3,"ExpiredTime":"2026-12-03 21:15:12",
		 "AccountAttributes":[{"Key":"grantSource","Value":"growth_travel","Type":3},{"Key":"grantReason","Value":"成长计划奖励","Type":0}]},
		{"AccountId":100000000000000001,"Uin":"100000000001","PackageName":"补偿包",
		 "CapacitySize":200,"CapacityRemain":100,"CapacityUsed":100,
		 "DeductionEndTime":` + fmt.Sprint(now.Add(20*24*time.Hour).UnixMilli()) + `,"Status":0,"Big":123456789012345678}
	]}}}}`, endA
}

func TestUserResourceSummaryPackages(t *testing.T) {
	body, endA := resourceBody()
	c := resourceStub(body)
	sum, err := c.UserResourceSummary(&auth.Auth{AccessToken: "at"}, 7*24*time.Hour)
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	// 聚合口径与引入明细前一致：逐包 (remain, size) 求和。
	if sum.Remain != 200 || sum.Total != 307 {
		t.Errorf("remain=%d total=%d, want 200/307", sum.Remain, sum.Total)
	}
	// 快过期只认「还有剩余 + 截止落在窗口内」的包：a 计入，b 已耗尽不计，c 在窗口外。
	if sum.Expiring != 100 {
		t.Errorf("expiring=%d, want 100", sum.Expiring)
	}
	if sum.TotalCount != 3 || sum.TotalDosage != 100 {
		t.Errorf("totals: count=%d dosage=%d, want 3/100", sum.TotalCount, sum.TotalDosage)
	}
	if len(sum.Packages) != 3 {
		t.Fatalf("packages=%d, want 3", len(sum.Packages))
	}

	a := sum.Packages[0]
	if a.Name != "CodeBuddy个人版国内运营裂变包" || a.Source != "daily_checkin" || a.Reason != "Buddy 加油站签到" {
		t.Errorf("package a: name=%q source=%q reason=%q", a.Name, a.Source, a.Reason)
	}
	if a.Size != 100 || a.Remain != 100 || a.Used != 0 || a.Status != 0 {
		t.Errorf("package a: size=%d remain=%d used=%d status=%d", a.Size, a.Remain, a.Used, a.Status)
	}
	// 截止取 CycleEndTime，按 UTC+8 解释——与 429 重置时间同一口径。
	if !a.EndTime.Equal(endA.Truncate(time.Second)) {
		t.Errorf("package a end=%s, want %s", a.EndTime, endA)
	}
	if !a.CreateTime.Equal(time.UnixMilli(1700000000000)) {
		t.Errorf("package a created=%s", a.CreateTime)
	}

	b := sum.Packages[1]
	if b.Remain != 0 || b.Used != 7 || b.Status != 3 {
		t.Errorf("package b: remain=%d used=%d status=%d, want 0/7/3", b.Remain, b.Used, b.Status)
	}
	if b.Source != "growth_travel" || b.Reason != "成长计划奖励" {
		t.Errorf("package b source=%q reason=%q", b.Source, b.Reason)
	}

	c2 := sum.Packages[2]
	// 没有 CycleEndTime：截止回落 DeductionEndTime（毫秒时间戳）。墙钟串只到秒，给 1 秒余量。
	if left := time.Until(c2.EndTime); left < 20*24*time.Hour-time.Second || left > 20*24*time.Hour+time.Second {
		t.Errorf("package c end=%s, want ≈ now+20d", c2.EndTime)
	}
	// 没有 grantSource 的包来源占位 other。
	if c2.Source != "other" || c2.Reason != "" {
		t.Errorf("package c source=%q reason=%q, want other/\"\"", c2.Source, c2.Reason)
	}
}

// TestUserResourceSummaryExpiringDisabled soon<=0 时禁用分桶：expiring 恒 0，其余不变。
func TestUserResourceSummaryExpiringDisabled(t *testing.T) {
	body, _ := resourceBody()
	sum, err := resourceStub(body).UserResourceSummary(&auth.Auth{AccessToken: "at"}, 0)
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if sum.Expiring != 0 {
		t.Errorf("expiring=%d, want 0 when disabled", sum.Expiring)
	}
	if sum.Remain != 200 || len(sum.Packages) != 3 {
		t.Errorf("remain=%d packages=%d, want 200/3", sum.Remain, len(sum.Packages))
	}
}

// TestPackageRawSanitized 原始字段要全，但账号主体标识不外发。
func TestPackageRawSanitized(t *testing.T) {
	body, _ := resourceBody()
	sum, err := resourceStub(body).UserResourceSummary(&auth.Auth{AccessToken: "at"}, 0)
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	raw := string(sum.Packages[0].Raw)
	if raw == "" {
		t.Fatal("package a has no raw fields")
	}
	for _, leak := range []string{`"AccountId":`, `"Uin":`, "100000000001", "100000000000000001"} {
		if strings.Contains(raw, leak) {
			t.Errorf("raw leaks account identifier %q: %s", leak, raw)
		}
	}
	// 属性对象内的键同样被排序，只断言打码值本身在。
	if !strings.Contains(raw, `"Value":"***"`) {
		t.Errorf("payerUin must be masked: %s", raw)
	}
	// 其余字段原样保留，供面板「全部字段」展示。
	for _, keep := range []string{`"DealName":"deal-20261105-000001"`, `"Region":"ap-others"`, `"PackageType":"1"`,
		`"grantSource"`, `"Buddy 加油站签到"`, `"CycleCapacityUsed":null`} {
		if !strings.Contains(raw, keep) {
			t.Errorf("raw lost field %s", keep)
		}
	}
	// 大整数按原始字面量保留：走 float64 会变成 123456789012345680。
	if got := string(sum.Packages[2].Raw); !strings.Contains(got, `"Big":123456789012345678`) {
		t.Errorf("big integer must keep its literal form: %s", got)
	}
}

// TestUserResourceSummaryDisplayFieldsLenient 展示字段的类型不对只该少显示，不能让余额
// 刷新整体失败——余额刷新同时承担着「余额恢复即解冻」，挂不起。
func TestUserResourceSummaryDisplayFieldsLenient(t *testing.T) {
	c := resourceStub(`{"code":0,"data":{"Response":{"Data":{"TotalCount":"7","TotalDosage":"abc","Accounts":[
		{"PackageName":"x","Status":"3","CreateTime":"not-a-number","AccountAttributes":"oops",
		 "CapacitySize":10,"CapacityRemain":4,"CapacityUsed":6}
	]}}}}`)
	sum, err := c.UserResourceSummary(&auth.Auth{AccessToken: "at"}, 0)
	if err != nil {
		t.Fatalf("summary must not fail on display fields: %v", err)
	}
	if sum.Remain != 4 || sum.Total != 10 {
		t.Errorf("remain=%d total=%d, want 4/10", sum.Remain, sum.Total)
	}
	// 数值以字符串给出时仍读得出来；实在读不出的保持缺省。
	if sum.Packages[0].Status != 3 {
		t.Errorf("status=%d, want 3 (string number is accepted)", sum.Packages[0].Status)
	}
	if !sum.Packages[0].CreateTime.IsZero() {
		t.Errorf("unparseable CreateTime must stay zero, got %s", sum.Packages[0].CreateTime)
	}
	if sum.Packages[0].Source != "other" {
		t.Errorf("source=%q, want other when attributes are malformed", sum.Packages[0].Source)
	}
	if sum.TotalCount != 7 || sum.TotalDosage != 0 {
		t.Errorf("totals count=%d dosage=%d, want 7/0", sum.TotalCount, sum.TotalDosage)
	}
}

// TestUserResourceSummaryStrictAggregationFields 聚合字段的类型不对仍然报错（与引入
// 明细之前逐字一致）：宁可这一跳刷新失败，也不能拿 0 当余额去解冻或选号。
func TestUserResourceSummaryStrictAggregationFields(t *testing.T) {
	c := resourceStub(`{"code":0,"data":{"Response":{"Data":{"Accounts":[
		{"CapacitySize":"100","CapacityRemain":"oops"}
	]}}}}`)
	if _, err := c.UserResourceSummary(&auth.Auth{AccessToken: "at"}, 0); err == nil {
		t.Fatal("malformed aggregation field must fail the query")
	}
}
