//go:build windows

package device

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	dnStarted      = 0x00000008
	dnHasProblem   = 0x00000400
	cmProbDisabled = 0x00000016
)

var procCMGetDevNodeStatus = windows.NewLazySystemDLL("cfgmgr32.dll").NewProc("CM_Get_DevNode_Status")

func Read() (Device, error) {
	set, info, name, instanceID, err := locateTarget()
	if err != nil {
		return Device{}, err
	}
	defer set.Close()

	enabled, err := isEnabled(info.DevInst)
	if err != nil {
		return Device{}, fmt.Errorf("读取触摸屏状态失败: %w", err)
	}
	return Device{Name: name, InstanceID: instanceID, Enabled: enabled}, nil
}

func SetEnabled(enabled bool) error {
	set, info, _, _, err := locateTarget()
	if err != nil {
		return err
	}
	defer set.Close()

	state := windows.DICS_DISABLE
	if enabled {
		state = windows.DICS_ENABLE
	}
	params := windows.PropChangeParams{
		ClassInstallHeader: *windows.MakeClassInstallHeader(windows.DIF_PROPERTYCHANGE),
		StateChange:        state,
		Scope:              windows.DICS_FLAG_GLOBAL,
	}
	if err := set.SetClassInstallParams(
		info,
		&params.ClassInstallHeader,
		uint32(unsafe.Sizeof(params)),
	); err != nil {
		return fmt.Errorf("准备修改触摸屏状态失败: %w", err)
	}
	runtime.KeepAlive(&params)
	if err := set.CallClassInstaller(windows.DIF_PROPERTYCHANGE, info); err != nil {
		return fmt.Errorf("修改触摸屏状态失败: %w", err)
	}
	return nil
}

func locateTarget() (windows.DevInfo, *windows.DevInfoData, string, string, error) {
	set, err := windows.SetupDiGetClassDevsEx(
		nil,
		"",
		0,
		windows.DIGCF_PRESENT|windows.DIGCF_ALLCLASSES,
		0,
		"",
	)
	if err != nil {
		return 0, nil, "", "", fmt.Errorf("枚举设备失败: %w", err)
	}

	var match *windows.DevInfoData
	var name string
	var instanceID string
	for index := 0; ; index++ {
		info, err := set.EnumDeviceInfo(index)
		if errors.Is(err, windows.ERROR_NO_MORE_ITEMS) {
			break
		}
		if err != nil {
			set.Close()
			return 0, nil, "", "", fmt.Errorf("读取设备列表失败: %w", err)
		}

		className, err := deviceProperty(set, info, windows.SPDRP_CLASS)
		if err != nil {
			if errors.Is(err, windows.ERROR_INVALID_DATA) {
				continue
			}
			set.Close()
			return 0, nil, "", "", fmt.Errorf("读取设备类别失败: %w", err)
		}
		if !matchesTarget(className, TargetName) {
			continue
		}

		deviceName, err := deviceProperty(set, info, windows.SPDRP_FRIENDLYNAME)
		if err != nil && errors.Is(err, windows.ERROR_INVALID_DATA) {
			deviceName, err = deviceProperty(set, info, windows.SPDRP_DEVICEDESC)
		}
		if err != nil {
			set.Close()
			return 0, nil, "", "", fmt.Errorf("读取设备名称失败: %w", err)
		}
		if !matchesTarget(className, deviceName) {
			continue
		}
		if match != nil {
			set.Close()
			return 0, nil, "", "", ErrAmbiguousDevice
		}

		instanceID, err = set.DeviceInstanceID(info)
		if err != nil {
			set.Close()
			return 0, nil, "", "", fmt.Errorf("读取设备实例路径失败: %w", err)
		}
		match = info
		name = deviceName
	}
	if match == nil {
		set.Close()
		return 0, nil, "", "", ErrDeviceNotFound
	}
	return set, match, name, instanceID, nil
}

func deviceProperty(set windows.DevInfo, info *windows.DevInfoData, property windows.SPDRP) (string, error) {
	value, err := set.DeviceRegistryProperty(info, property)
	if err != nil {
		return "", err
	}
	name, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("设备属性 %d 不是字符串", property)
	}
	return name, nil
}

func isEnabled(devInst windows.DEVINST) (bool, error) {
	var status uint32
	var problem uint32
	result, _, _ := procCMGetDevNodeStatus.Call(
		uintptr(unsafe.Pointer(&status)),
		uintptr(unsafe.Pointer(&problem)),
		uintptr(devInst),
		0,
	)
	if result != 0 {
		return false, fmt.Errorf("Config Manager 错误码 0x%X", result)
	}
	if status&dnHasProblem != 0 && problem == cmProbDisabled {
		return false, nil
	}
	if status&dnStarted != 0 {
		return true, nil
	}
	return false, fmt.Errorf("无法确定设备状态（状态 0x%X，问题码 0x%X）", status, problem)
}
