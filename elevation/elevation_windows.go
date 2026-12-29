//go:build windows

package elevation

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"unsafe"

	"github.com/orgmi/touch-screen-toggle-app/device"
	"golang.org/x/sys/windows"
)

const (
	seeMaskNoCloseProcess = 0x00000040
	swHide                = 0
	exitDeviceNotFound    = 0xE0000001
	exitAmbiguousDevice   = 0xE0000002
	exitGenericFailure    = 0xE0000003
	exitWindowsError      = 0x80000000
)

var procShellExecuteExW = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

type shellExecuteInfo struct {
	size       uint32
	mask       uint32
	window     uintptr
	verb       *uint16
	file       *uint16
	parameters *uint16
	directory  *uint16
	show       int32
	instance   windows.Handle
	idList     uintptr
	class      *uint16
	classKey   windows.Handle
	hotKey     uint32
	icon       windows.Handle
	process    windows.Handle
}

var ErrElevationCancelled = errors.New("已取消管理员权限请求")

func RequestSetEnabled(enabled bool) error {
	if windows.GetCurrentProcessToken().IsElevated() {
		return device.SetEnabled(enabled)
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("获取程序路径失败: %w", err)
	}
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(executable)
	if err != nil {
		return err
	}
	action := "disable"
	if enabled {
		action = "enable"
	}
	parametersText := "--touchscreen-action=" + action
	if instanceID := device.InstanceIDOverride(); instanceID != "" {
		parametersText += " " + syscall.EscapeArg("--touchscreen-instance-id="+instanceID)
	}
	parameters, err := windows.UTF16PtrFromString(parametersText)
	if err != nil {
		return err
	}

	info := shellExecuteInfo{
		size:       uint32(unsafe.Sizeof(shellExecuteInfo{})),
		mask:       seeMaskNoCloseProcess,
		verb:       verb,
		file:       file,
		parameters: parameters,
		show:       swHide,
	}
	result, _, callErr := procShellExecuteExW.Call(uintptr(unsafe.Pointer(&info)))
	if result == 0 {
		if errors.Is(callErr, windows.ERROR_CANCELLED) {
			return ErrElevationCancelled
		}
		if callErr == nil {
			return errors.New("启动管理员操作失败")
		}
		return fmt.Errorf("启动管理员操作失败: %w", callErr)
	}
	if info.process == 0 {
		return errors.New("无法等待管理员操作完成")
	}
	defer windows.CloseHandle(info.process)

	if _, err := windows.WaitForSingleObject(info.process, windows.INFINITE); err != nil {
		return fmt.Errorf("等待管理员操作失败: %w", err)
	}
	var exitCode uint32
	if err := windows.GetExitCodeProcess(info.process, &exitCode); err != nil {
		return fmt.Errorf("读取管理员操作结果失败: %w", err)
	}
	return childExitError(exitCode)
}

func HandleChild(args []string) bool {
	request, ok := parseChildArgs(args)
	if !ok {
		return false
	}
	if request.instanceID != "" {
		_ = os.Setenv(device.InstanceIDEnvVar, request.instanceID)
	}
	if err := device.SetEnabled(request.enable); err != nil {
		os.Exit(int(childExitCode(err)))
	}
	os.Exit(0)
	return true
}

func childExitCode(err error) uint32 {
	switch {
	case errors.Is(err, device.ErrDeviceNotFound):
		return exitDeviceNotFound
	case errors.Is(err, device.ErrAmbiguousDevice):
		return exitAmbiguousDevice
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		return exitWindowsError | uint32(errno)
	}
	return exitGenericFailure
}

func childExitError(code uint32) error {
	switch code {
	case 0:
		return nil
	case exitDeviceNotFound:
		return device.ErrDeviceNotFound
	case exitAmbiguousDevice:
		return device.ErrAmbiguousDevice
	case exitGenericFailure:
		return errors.New("触摸屏操作失败，请检查设备状态后重试")
	}
	if code&exitWindowsError != 0 {
		win32Code := code &^ exitWindowsError
		if win32Code == uint32(windows.ERROR_ACCESS_DENIED) {
			return fmt.Errorf("权限不足（Windows 错误代码 0x%X）", win32Code)
		}
		return fmt.Errorf("Windows 操作失败（错误代码 0x%X）", win32Code)
	}
	return fmt.Errorf("管理员操作失败（错误代码 0x%X）", code)
}
