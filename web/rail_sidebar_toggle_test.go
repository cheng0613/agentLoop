package web

import (
	"os"
	"strings"
	"testing"
)

// 图标栏只有一种形态：76px，图标在上、11px 文字在下（与设计稿一致）。
// 没有展开态，也没有菜单图标；前进 / 后退回到图标栏顶部工具条（设计稿位置）。
func TestRailIsIconOnly(t *testing.T) {
	htmlRaw, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlRaw)

	if strings.Contains(html, "railSidebarToggle") {
		t.Fatal("icon rail has no expand/collapse toggle")
	}

	// 前进 / 后退在图标栏顶部工具条里（设计稿位置）：品牌之下、导航之上。
	brand := strings.Index(html, `class="rail-brand"`)
	nav := strings.Index(html, `<nav class="rail-nav">`)
	context := strings.Index(html, `<div class="page-context">`)
	head := strings.Index(html, `<div class="rail-head">`)
	back := strings.Index(html, `id="railBackBtn"`)
	forward := strings.Index(html, `id="railForwardBtn"`)
	if brand < 0 || head < 0 || nav < 0 || back < 0 || forward < 0 {
		t.Fatal("the rail head must carry the back/forward buttons")
	}
	if !(brand < head && head < back && back < forward && forward < nav) {
		t.Fatal("rail order must stay 品牌 → 工具条（后退 → 前进）→ 导航")
	}
	if strings.Contains(html, "railMenuBtn") {
		t.Fatal("the rail head no longer carries a menu button")
	}
	if back > context {
		t.Fatal("back/forward belong to the rail head, not the topbar")
	}

	// 导航入口的文字仍然在 DOM 里（i18n 与辅助技术用），只是 CSS 不显示。
	for _, label := range []string{"AI 工作台", "运行分析", "看板", "设置"} {
		if !strings.Contains(html, `<span class="rail-label">`+label+`</span>`) {
			t.Fatalf("rail entry %s must keep its label text", label)
		}
	}

	// 待我确认在顶栏右侧（占用原语言切换的位置），是弹窗入口而非可导航页面。
	actions := strings.Index(html, `class="top-actions"`)
	approvals := strings.Index(html, `id="railApprovalsBtn"`)
	if actions < 0 || approvals < actions {
		t.Fatal("待我确认 must sit in the topbar actions row")
	}
	if strings.Contains(html, `id="langToggle"`) {
		t.Fatal("语言切换 moved into the profile popover, not the topbar")
	}
	if strings.Contains(html, `data-view="approvals"`) {
		t.Fatal("approvals must no longer be a navigable view")
	}
	for _, moved := range []string{"流程模板", "运行记录", "定时任务"} {
		if strings.Contains(html, `<span class="rail-label">`+moved+`</span>`) {
			t.Fatalf("%s moved into the settings sidebar and must not stay on the rail", moved)
		}
	}

	appSrc, err := os.ReadFile("app.js")
	if err != nil {
		t.Fatal(err)
	}
	app := string(appSrc)
	for _, gone := range []string{"setPlatformRailExpanded", "platformRailExpanded", "platform-rail-expanded", "RAIL_EXPANDED_KEY", "railSidebarToggle"} {
		if strings.Contains(app, gone) {
			t.Fatalf("app.js must not keep the rail expand logic (%s)", gone)
		}
	}

	cssSrc, err := os.ReadFile("product-v4.css")
	if err != nil {
		t.Fatal(err)
	}
	sheet := string(cssSrc)
	if strings.Contains(sheet, "--rail-w: 240px") {
		t.Fatal("icon rail must not have an expanded 240px state")
	}
	if !strings.Contains(sheet, "--rail-w: 76px") {
		t.Fatal("icon rail is 76px wide, as in the design draft")
	}
	if !strings.Contains(sheet, ".rail-label{") || !strings.Contains(sheet, "font-size: 11px") {
		t.Fatal("rail rows show the icon plus an 11px label")
	}
	if !strings.Contains(html, `class="rail-brand"`) {
		t.Fatal("the icon rail carries the brand mark at the top")
	}
	if strings.Contains(sheet, "platform-rail-collapsed") || strings.Contains(sheet, "--rail-w: 0px") {
		t.Fatal("icon rail must stay visible when labels are hidden")
	}
}
