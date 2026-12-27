// curl 是 Windows 的 curl.exe 的薄封装。
//
// 为什么需要它：PowerShell 5.1 把 curl 定义成 Invoke-WebRequest 的别名，
// 别名优先于 PATH 里的 curl.exe，所以窗口里敲 curl -i 会报“缺少 Uri”。
// 删别名要改用户 PowerShell 配置文件，本机该目录不可写，因此用这个可执行文件
// 放在项目 bin 目录，并由项目根 README 的“如何在 PowerShell 里用 curl”说明
// 如何让 curl 走到这里（Remove-Item Alias:curl 后即可）。
package main

import (
	"os"
	"os/exec"
)

func main() {
	const realCurl = `C:\Windows\System32\curl.exe`
	cmd := exec.Command(realCurl, os.Args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			os.Exit(ee.ExitCode())
		}
		os.Exit(1)
	}
}
