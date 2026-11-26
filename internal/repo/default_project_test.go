package repo

import (
	"testing"

	"agentflow/internal/domain"
)

// 角色和 SOP 都必须落在某个项目里；内置的「个人空间」保证每个账号不用先
// 决定项目就能起草，且重复调用不会覆盖管理员改过的名称和成员。
func TestEnsureDefaultProjectIsIdempotent(t *testing.T) {
	st, err := OpenTest()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	if _, ok := st.Project(domain.DefaultProjectID); ok {
		t.Fatal("fixture already has the default project")
	}
	if err := st.EnsureDefaultProject(); err != nil {
		t.Fatal(err)
	}
	created, ok := st.Project(domain.DefaultProjectID)
	if !ok {
		t.Fatal("default project was not created")
	}
	if created.Name != domain.DefaultProjectName || created.Key == "" {
		t.Fatalf("default project looks wrong: %+v", created)
	}
	created.Name = "改过的名字"
	created.Members = []domain.ProjectMember{{UserID: 7, Role: "member"}}
	if err := st.PutProject(created); err != nil {
		t.Fatal(err)
	}
	if err := st.EnsureDefaultProject(); err != nil {
		t.Fatal(err)
	}
	again, _ := st.Project(domain.DefaultProjectID)
	if again.Name != "改过的名字" || len(again.Members) != 1 {
		t.Fatalf("existing default project must be left alone: %+v", again)
	}
}
