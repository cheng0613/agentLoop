package web

import (
	"os/exec"
	"testing"
)

// 没有可见 SOP 时 state.workflow 是 null；画布、属性面板和流程头都必须走
// 空态，不能抛 "can't access property nodes, state.workflow is null"。
func TestFlowViewsRenderWithoutOpenWorkflow(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	if out, err := exec.Command(node, "flow_null_workflow_test.js", appBundlePath(t)).CombinedOutput(); err != nil {
		t.Fatalf("null workflow render: %v\n%s", err, out)
	}
}
