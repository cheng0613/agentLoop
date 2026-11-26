package httpapi

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"agentflow/internal/engine"
	"agentflow/internal/repo"
	"agentflow/internal/runtime"
	"agentflow/internal/tracker"
)

// 对话里让模型建角色（例如“按这个 SOP 把角色也建了”）时，模型常常省略
// projectId，保存端点却必填。平台必须按会话所在项目补齐，否则用户会看到
// “角色需要 projectId”这种自己无法处理的报错。
func TestAssistantToolSaveFillsChatProject(t *testing.T) {
	st, err := repo.OpenTest()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	user, ok := st.UserByLoginName("demo-owner")
	if !ok {
		t.Fatal("seed user")
	}
	api := New(st, engine.New(st, runtime.NewManager(filepath.Join(t.TempDir(), "workspaces"))), tracker.NewService(), "", "")
	h := &assistantHandlers{deps: &deps{repo: st}, api: api}
	ctx := withAssistantExecMode(context.Background(), assistantExecMode{AutoWrite: true})
	if _, err := h.callAssistantPlatform(ctx, user, "platform", assistantMCPCall{
		Tool:      "agents_save",
		Arguments: map[string]any{"body": map[string]any{"id": "sop-role", "name": "SOP 角色"}},
	}); err != nil {
		t.Fatalf("tool save should fill the chat project: %v", err)
	}
	agent, ok := st.Agent("sop-role")
	if !ok || agent.ProjectID != "platform" {
		t.Fatalf("agent should land in the chat project: %+v", agent)
	}
	// 没有项目的对话不该拿到保存端点的“角色需要 projectId”：
	// 平台要直接说明用户点哪里，模型也不必再猜一个项目塞进 body。
	if _, err := h.callAssistantPlatform(ctx, user, "", assistantMCPCall{
		Tool:      "agents_save",
		Arguments: map[string]any{"body": map[string]any{"id": "loose-role", "name": "无项目角色"}},
	}); err == nil || !strings.Contains(err.Error(), "没有绑定项目") {
		t.Fatalf("a project-less chat must explain the missing project, got %v", err)
	}
	if _, ok := st.Agent("loose-role"); ok {
		t.Fatal("no agent may be created without a project")
	}
	// 读取工具在个人对话里照常可用。
	if _, err := h.callAssistantPlatform(ctx, user, "", assistantMCPCall{Tool: "agents_list"}); err != nil {
		t.Fatalf("reads should still work without a project: %v", err)
	}
	// 平台级资源（新建项目）不受影响。
	if _, err := h.callAssistantPlatform(ctx, user, "", assistantMCPCall{
		Tool:      "projects_save",
		Arguments: map[string]any{"body": map[string]any{"id": "loose-project", "name": "无项目也能建项目"}},
	}); err != nil {
		t.Fatalf("global saves should still work without a project: %v", err)
	}
	// 模型显式写到别的项目时必须继续被拦住，不能靠补齐蒙混过去。
	if _, err := h.callAssistantPlatform(ctx, user, "platform", assistantMCPCall{
		Tool:      "agents_save",
		Arguments: map[string]any{"body": map[string]any{"id": "other-role", "name": "别处角色", "projectId": "other"}},
	}); err == nil {
		t.Fatal("a write for another project must be rejected")
	}
}
