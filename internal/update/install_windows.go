//go:build windows

package update

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
)

const createNoWindow = 0x08000000

func LaunchInstaller(opts InstallOptions) error {
	if strings.TrimSpace(opts.InstallerPath) == "" {
		return errors.New("缺少更新安装包")
	}
	if strings.TrimSpace(opts.CurrentExecutable) == "" {
		return errors.New("缺少当前应用路径")
	}
	if opts.CurrentPID <= 0 {
		return errors.New("缺少当前进程号")
	}

	installDir := filepath.Dir(opts.CurrentExecutable)
	appPath := filepath.Join(installDir, filepath.Base(opts.CurrentExecutable))
	logPath := opts.LogPath
	if logPath == "" {
		logPath = filepath.Join(installDir, "update.log")
	}

	script := buildInstallerScript(opts, installDir, appPath, logPath)
	encoded := encodePowerShell(script)

	powershellPath := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	if _, err := os.Stat(powershellPath); err != nil {
		powershellPath = "powershell.exe"
	}
	cmd := exec.Command(
		powershellPath,
		"-NoProfile",
		"-NonInteractive",
		"-WindowStyle", "Hidden",
		"-ExecutionPolicy", "Bypass",
		"-EncodedCommand", encoded,
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动更新程序失败：%w", err)
	}
	_ = cmd.Process.Release()
	return nil
}

func buildInstallerScript(opts InstallOptions, installDir, appPath, logPath string) string {
	return fmt.Sprintf(`$ErrorActionPreference = 'SilentlyContinue'
$logPath = %s
$installerPath = %s
$installDir = %s
$appPath = %s
$waitPid = %d
for ($i = 0; $i -lt 200; $i++) {
  if (-not (Get-Process -Id $waitPid -ErrorAction SilentlyContinue)) { break }
  Start-Sleep -Milliseconds 100
}
if (Get-Process -Id $waitPid -ErrorAction SilentlyContinue) {
  Stop-Process -Id $waitPid -Force -ErrorAction SilentlyContinue
  Start-Sleep -Milliseconds 300
}
try {
  $psi = New-Object System.Diagnostics.ProcessStartInfo
  $psi.FileName = $installerPath
  $psi.Arguments = '/S /D=' + $installDir
  $psi.UseShellExecute = $false
  $psi.CreateNoWindow = $true
  $psi.WindowStyle = [System.Diagnostics.ProcessWindowStyle]::Hidden
  $process = [System.Diagnostics.Process]::Start($psi)
  $process.WaitForExit()
  Add-Content -LiteralPath $logPath -Value ("installer exit=" + $process.ExitCode)
} catch {
  Add-Content -LiteralPath $logPath -Value ("update failed: " + $_.Exception.Message)
}
if (Test-Path -LiteralPath $appPath) {
  Start-Process -FilePath $appPath -WorkingDirectory $installDir
}
Remove-Item -LiteralPath $installerPath -Force -ErrorAction SilentlyContinue
`, quotePowerShell(logPath), quotePowerShell(opts.InstallerPath), quotePowerShell(installDir), quotePowerShell(appPath), opts.CurrentPID)
}

func quotePowerShell(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func encodePowerShell(script string) string {
	runes := utf16.Encode([]rune(script))
	data := make([]byte, len(runes)*2)
	for index, value := range runes {
		data[index*2] = byte(value)
		data[index*2+1] = byte(value >> 8)
	}
	return base64.StdEncoding.EncodeToString(data)
}
