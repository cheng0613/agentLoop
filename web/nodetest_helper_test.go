package web

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// runNodeScript 把脚本写进临时文件再交给 node 执行，返回合并输出与执行错误。
//
// 为什么不用 exec.Command(node, "-e", script)：Windows 上 node 的 -e 参数在
// 第一个换行处就断了，多行脚本只跑第一行——断言一个都不执行，进程还以 0
// 退出，测试于是"通过"得毫无意义；脚本长一点则直接报「命令行太长」。
// 写成文件后两个平台行为一致。
//
// args 追加在脚本路径之后。注意 node 的 argv 会因此多一项脚本路径：
// 用 -e 时 argv.slice(1) 是第一个参数，用文件时要改成 slice(2)。
func runNodeScript(t *testing.T, script string, args ...string) ([]byte, error) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	file := filepath.Join(t.TempDir(), "script.js")
	if err := os.WriteFile(file, []byte(script), 0o600); err != nil {
		t.Fatalf("write node script: %v", err)
	}
	return exec.Command(node, append([]string{file}, args...)...).CombinedOutput()
}
