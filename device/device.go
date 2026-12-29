package device

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// InstanceIDEnvVar overrides automatic touchscreen detection with an exact
// device instance ID, for example:
// HID\VEN_8086&DEV_E448&SUBSYS_24241D72&REV_01&COL01\4&199C1487&0&0000
const InstanceIDEnvVar = "TOUCHSCREEN_TOGGLE_INSTANCE_ID"

const (
	touchscreenUsagePage = 0x000D // HID Usage Page: Digitizers
	touchscreenUsage     = 0x0004 // HID Usage: Touch Screen
)

var (
	ErrDeviceNotFound  = errors.New("找不到设备")
	ErrAmbiguousDevice = errors.New("找到多个触摸屏设备")
)

type Device struct {
	Name       string
	InstanceID string
	Enabled    bool
}

type deviceCandidate struct {
	ClassName   string
	HardwareIDs []string
	DisplayName string
	InstanceID  string
}

func InstanceIDOverride() string {
	return strings.TrimSpace(os.Getenv(InstanceIDEnvVar))
}

func selectTarget(candidates []deviceCandidate, instanceIDOverride string) (deviceCandidate, error) {
	override := strings.TrimSpace(instanceIDOverride)
	matched := make([]deviceCandidate, 0, 1)
	for _, candidate := range candidates {
		if !isHIDClass(candidate.ClassName) {
			continue
		}
		if override != "" {
			if strings.EqualFold(strings.TrimSpace(candidate.InstanceID), override) {
				matched = append(matched, candidate)
			}
			continue
		}
		if matchesTarget(candidate.ClassName, candidate.HardwareIDs, candidate.DisplayName) {
			matched = append(matched, candidate)
		}
	}

	switch len(matched) {
	case 0:
		if override != "" {
			return deviceCandidate{}, fmt.Errorf("%w：未找到指定的设备实例 %s", ErrDeviceNotFound, override)
		}
		return deviceCandidate{}, ErrDeviceNotFound
	case 1:
		return matched[0], nil
	default:
		instanceIDs := make([]string, len(matched))
		for i, candidate := range matched {
			instanceIDs[i] = candidate.InstanceID
		}
		return deviceCandidate{}, fmt.Errorf("%w：%s", ErrAmbiguousDevice, strings.Join(instanceIDs, "、"))
	}
}

func matchesTarget(className string, hardwareIDs []string, displayName string) bool {
	if !isHIDClass(className) {
		return false
	}
	if isTouchpadName(displayName) {
		return false
	}
	return hasHIDUsage(hardwareIDs, touchscreenUsagePage, touchscreenUsage)
}

func isHIDClass(className string) bool {
	return strings.EqualFold(strings.TrimSpace(className), "HIDClass")
}

var touchpadNameKeywords = []string{"touchpad", "touch pad", "触摸板", "触控板"}

func isTouchpadName(displayName string) bool {
	name := strings.ToLower(strings.TrimSpace(displayName))
	if name == "" {
		return false
	}
	for _, keyword := range touchpadNameKeywords {
		if strings.Contains(name, keyword) {
			return true
		}
	}
	return false
}

func hasHIDUsage(hardwareIDs []string, usagePage, usage uint16) bool {
	suffix := fmt.Sprintf("UP:%04X_U:%04X", usagePage, usage)
	for _, raw := range hardwareIDs {
		id := strings.ToUpper(strings.TrimSpace(raw))
		if !strings.HasSuffix(id, suffix) {
			continue
		}
		if len(id) == len(suffix) {
			return true
		}
		switch id[len(id)-len(suffix)-1] {
		case '_', '&', '\\':
			return true
		}
	}
	return false
}
