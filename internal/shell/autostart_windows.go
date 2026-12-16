//go:build windows

package shell

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
)

// autoStartTaskName 是登录时以最高权限运行启动器的计划任务名。
const autoStartTaskName = "FishLauncher"

// createNoWindow 让 schtasks.exe 不创建控制台窗口。
const createNoWindow = 0x08000000

// autostartTaskXML 是注册计划任务用的任务定义：
//   - 登录时触发，使用最高权限（HighestAvailable）运行当前 exe；
//   - 允许电池供电时启动，切到电池时也不停止（DisallowStartIfOnBatteries /
//     StopIfGoingOnBatteries 均为 false）；
//   - 不设置 72 小时运行时限（ExecutionTimeLimit 为 PT0S），启动器可以常驻。
//
// 两个 %s 依次是当前用户的 SID/账号和可执行文件路径，写入前做 XML 转义。
const autostartTaskXML = `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <URI>\FishLauncher</URI>
  </RegistrationInfo>
  <Principals>
    <Principal id="Author">
      <UserId>%s</UserId>
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>HighestAvailable</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>false</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable>
    <IdleSettings>
      <Duration>PT10M</Duration>
      <WaitTimeout>PT1H</WaitTimeout>
      <StopOnIdleEnd>false</StopOnIdleEnd>
      <RestartOnIdle>false</RestartOnIdle>
    </IdleSettings>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>false</Hidden>
    <RunOnlyIfIdle>false</RunOnlyIfIdle>
    <WakeToRun>false</WakeToRun>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>7</Priority>
  </Settings>
  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>
    </LogonTrigger>
  </Triggers>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
    </Exec>
  </Actions>
</Task>
`

// schtasksPath 优先使用 System32 下的完整路径，避免 PATH 被替换。
func schtasksPath() string {
	if root := os.Getenv("SystemRoot"); root != "" {
		path := filepath.Join(root, "System32", "schtasks.exe")
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return "schtasks.exe"
}

// runSchtasks 执行 schtasks 并返回合并后的输出，用于错误信息。
func runSchtasks(args ...string) (string, error) {
	cmd := exec.Command(schtasksPath(), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return strings.TrimSpace(out.String()), err
}

// autostartEnabled 报告登录计划任务是否已经存在。
func autostartEnabled() bool {
	_, err := runSchtasks("/Query", "/TN", autoStartTaskName)
	return err == nil
}

// setAutostart 创建或删除登录时以最高权限启动当前 exe 的计划任务。
// 创建任务需要管理员权限；失败时返回包含 schtasks 输出的错误。
func setAutostart(enabled bool) error {
	if !enabled {
		if !autostartEnabled() {
			return nil
		}
		out, err := runSchtasks("/Delete", "/TN", autoStartTaskName, "/F")
		if err != nil {
			return fmt.Errorf("schtasks delete: %w: %s", err, out)
		}
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	userID := currentTaskUserID()
	if userID == "" {
		return fmt.Errorf("cannot determine current user for autostart task")
	}
	definition := fmt.Sprintf(autostartTaskXML, escapeXMLText(userID), escapeXMLText(exe))
	file, err := os.CreateTemp("", "fishlauncher-task-*.xml")
	if err != nil {
		return err
	}
	tempPath := file.Name()
	if closeErr := file.Close(); closeErr != nil {
		os.Remove(tempPath)
		return closeErr
	}
	defer os.Remove(tempPath)
	if err := writeUTF16XML(tempPath, definition); err != nil {
		return err
	}
	out, err := runSchtasks("/Create", "/TN", autoStartTaskName, "/XML", tempPath, "/F")
	if err != nil {
		return fmt.Errorf("schtasks create: %w: %s", err, out)
	}
	return nil
}

// currentTaskUserID 返回当前用户的 SID（取不到时退回账号名），用于任务
// 的主体；Priority 等其余配置由任务 XML 固定。
func currentTaskUserID() string {
	if current, err := user.Current(); err == nil {
		if current.Uid != "" {
			return current.Uid
		}
		if current.Username != "" {
			return current.Username
		}
	}
	domain := strings.TrimSpace(os.Getenv("USERDOMAIN"))
	name := strings.TrimSpace(os.Getenv("USERNAME"))
	if domain != "" && name != "" {
		return domain + `\` + name
	}
	return name
}

func escapeXMLText(value string) string {
	var out strings.Builder
	_ = xml.EscapeText(&out, []byte(value))
	return out.String()
}

// writeUTF16XML 把任务定义写成带 BOM 的 UTF-16LE 文件；schtasks /XML
// 需要 UTF-16 编码的 Unicode 文件。
func writeUTF16XML(path, definition string) error {
	encoded := utf16.Encode([]rune(definition))
	data := make([]byte, 2+len(encoded)*2)
	data[0], data[1] = 0xFF, 0xFE
	for i, value := range encoded {
		binary.LittleEndian.PutUint16(data[2+i*2:], value)
	}
	return os.WriteFile(path, data, 0o600)
}
