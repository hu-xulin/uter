package service

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// 临时验证：用真实官网 markdown 验证 Gemini 生效日期解析器输出。
func TestZZTmpGeminiRealDoc(t *testing.T) {
	doc, err := os.ReadFile("/tmp/gemini-4-argon.md")
	if err != nil {
		t.Fatal(err)
	}
	section := pricingSectionByHeading(string(doc), "##", "Pricing")
	fmt.Printf("ZZTMP section len=%d first 500=%q\n", len(section), section[:min(500, len(section))])
	for _, line := range strings.Split(section, "\n") {
		lower := strings.ToLower(strings.TrimSpace(line))
		if strings.Contains(lower, "input price") || strings.Contains(lower, "$2.00") || strings.Contains(lower, "$4.00") || strings.Contains(lower, "starting december") {
			m := geminiPricePattern.FindStringSubmatch(line)
			fmt.Printf("ZZTMP LINE %q -> price=%v dated=%+v\n", line, m, newGeminiDatedAmount(2, line))
		}
	}
	for _, date := range []string{"2026-11-30", "2026-12-01", "2026-12-02"} {
		ts, _ := time.Parse("2006-01-02", date)
		entry := parseGeminiModelDetailPricingAt(string(doc), ts)
		fmt.Printf("ZZTMP date=%s entry=%v\n", date, entry)
	}
}
