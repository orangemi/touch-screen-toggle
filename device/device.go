package device

import (
	"errors"
	"strings"
)

const TargetName = "符合 HID 标准的触摸屏"

var (
	ErrDeviceNotFound  = errors.New("找不到设备")
	ErrAmbiguousDevice = errors.New("找到多个同名触摸屏设备")
)

type Device struct {
	Name       string
	InstanceID string
	Enabled    bool
}

func matchesTarget(className, deviceName string) bool {
	return strings.EqualFold(strings.TrimSpace(className), "HIDClass") &&
		strings.EqualFold(strings.TrimSpace(deviceName), TargetName)
}
