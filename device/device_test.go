package device

import (
	"errors"
	"strings"
	"testing"
)

func TestMatchesTargetUsesHIDUsageIndependentOfLanguage(t *testing.T) {
	tests := []struct {
		name        string
		className   string
		hardwareIDs []string
		displayName string
		want        bool
	}{
		{
			name:      "chinese windows touchscreen",
			className: "HIDClass",
			hardwareIDs: []string{
				"HID\\VEN_8086&DEV_E448&SUBSYS_24241D72&REV_01&COL01",
				"HID\\VEN_8086&DEV_E448&SUBSYS_24241D72&COL01",
				"HID\\VEN_8086&DEV_E448&CC_090100&COL01",
				"HID\\VEN_8086&DEV_E448&CC_0901&COL01",
				"HID\\VID_2808&UP:000D_U:0004",
				"HID_DEVICE_UP:000D_U:0004",
				"HID_DEVICE",
			},
			displayName: "符合 HID 标准的触摸屏",
			want:        true,
		},
		{
			name:        "english windows touchscreen",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:0004"},
			displayName: "HID-compliant touch screen",
			want:        true,
		},
		{
			name:        "other display language",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:0004"},
			displayName: "HID 準拠タッチ スクリーン",
			want:        true,
		},
		{
			name:        "vendor prefixed usage id",
			className:   "HIDClass",
			hardwareIDs: []string{"HID\\VID_2808&UP:000D_U:0004"},
			displayName: "HID-compliant touch screen",
			want:        true,
		},
		{
			name:        "lowercase usage id",
			className:   "HIDClass",
			hardwareIDs: []string{"hid_device_up:000d_u:0004"},
			want:        true,
		},
		{
			name:        "trimmed usage id",
			className:   " HIDClass ",
			hardwareIDs: []string{" HID_DEVICE_UP:000D_U:0004 "},
			want:        true,
		},
		{
			name:        "precision touchpad usage",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:0005"},
			displayName: "Precision Touchpad",
		},
		{
			name:        "localized touchpad",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:0005"},
			displayName: "符合 HID 标准的触摸板",
		},
		{
			name:        "mouse usage",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_SYSTEM_MOUSE"},
			displayName: "HID-compliant mouse",
		},
		{
			name:        "pen usage",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:0002"},
			displayName: "HID-compliant pen",
		},
		{
			name:        "touchpad name excluded despite touchscreen usage",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:0004"},
			displayName: "Precision Touchpad",
		},
		{
			name:        "touch pad name excluded",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:0004"},
			displayName: "HID-compliant touch pad",
		},
		{
			name:        "chinese touchpad name excluded",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:0004"},
			displayName: "符合 HID 标准的触摸板",
		},
		{
			name:        "chinese trackpad name excluded",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:0004"},
			displayName: "精密触控板",
		},
		{
			name:        "same name outside HID class",
			className:   "Mouse",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:0004"},
			displayName: "HID-compliant touch screen",
		},
		{
			name:        "localized name without usage id",
			className:   "HIDClass",
			hardwareIDs: []string{"HID\\VEN_8086&DEV_E448&COL01"},
			displayName: "符合 HID 标准的触摸屏",
		},
		{
			name:        "usage id with extra digit",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:00040"},
		},
		{
			name:        "usage id with extra suffix",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_UP:000D_U:0004_EXTRA"},
		},
		{
			name:        "usage id without delimiter boundary",
			className:   "HIDClass",
			hardwareIDs: []string{"HID_DEVICE_XUP:000D_U:0004"},
		},
		{
			name:        "no hardware ids",
			className:   "HIDClass",
			displayName: "HID-compliant touch screen",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matchesTarget(tt.className, tt.hardwareIDs, tt.displayName); got != tt.want {
				t.Fatalf("matchesTarget(%q, %q, %q) = %v, want %v", tt.className, tt.hardwareIDs, tt.displayName, got, tt.want)
			}
		})
	}
}

func TestSelectTarget(t *testing.T) {
	touchscreen := deviceCandidate{
		ClassName:   "HIDClass",
		HardwareIDs: []string{"HID_DEVICE_UP:000D_U:0004"},
		DisplayName: "HID-compliant touch screen",
		InstanceID:  "HID\\TOUCH\\1",
	}
	secondTouchscreen := deviceCandidate{
		ClassName:   "HIDClass",
		HardwareIDs: []string{"HID_DEVICE_UP:000D_U:0004"},
		DisplayName: "符合 HID 标准的触摸屏",
		InstanceID:  "HID\\TOUCH\\2",
	}
	touchpad := deviceCandidate{
		ClassName:   "HIDClass",
		HardwareIDs: []string{"HID_DEVICE_UP:000D_U:0005"},
		DisplayName: "Precision Touchpad",
		InstanceID:  "HID\\PAD\\1",
	}

	t.Run("selects single match", func(t *testing.T) {
		got, err := selectTarget([]deviceCandidate{touchpad, touchscreen}, "")
		if err != nil {
			t.Fatalf("selectTarget returned error: %v", err)
		}
		if got.InstanceID != touchscreen.InstanceID {
			t.Fatalf("selected %q, want %q", got.InstanceID, touchscreen.InstanceID)
		}
	})

	t.Run("no match", func(t *testing.T) {
		_, err := selectTarget([]deviceCandidate{touchpad}, "")
		if !errors.Is(err, ErrDeviceNotFound) {
			t.Fatalf("selectTarget error = %v, want ErrDeviceNotFound", err)
		}
	})

	t.Run("ambiguous lists candidates", func(t *testing.T) {
		_, err := selectTarget([]deviceCandidate{touchscreen, secondTouchscreen}, "")
		if !errors.Is(err, ErrAmbiguousDevice) {
			t.Fatalf("selectTarget error = %v, want ErrAmbiguousDevice", err)
		}
		if !strings.Contains(err.Error(), touchscreen.InstanceID) || !strings.Contains(err.Error(), secondTouchscreen.InstanceID) {
			t.Fatalf("ambiguous error %q does not list candidate instance IDs", err.Error())
		}
	})

	t.Run("override selects exact instance", func(t *testing.T) {
		unrecognized := deviceCandidate{
			ClassName:   "HIDClass",
			HardwareIDs: []string{"HID\\VEN_1234&DEV_5678&COL01"},
			DisplayName: "Vendor Touch Panel",
			InstanceID:  "HID\\VENDOR\\TOUCH\\1",
		}
		got, err := selectTarget([]deviceCandidate{touchpad, unrecognized}, strings.ToLower(unrecognized.InstanceID))
		if err != nil {
			t.Fatalf("selectTarget returned error: %v", err)
		}
		if got.InstanceID != unrecognized.InstanceID {
			t.Fatalf("selected %q, want %q", got.InstanceID, unrecognized.InstanceID)
		}
	})

	t.Run("override ignores non HID class", func(t *testing.T) {
		nonHID := deviceCandidate{
			ClassName:  "Mouse",
			InstanceID: "HID\\OTHER\\1",
		}
		_, err := selectTarget([]deviceCandidate{nonHID}, nonHID.InstanceID)
		if !errors.Is(err, ErrDeviceNotFound) {
			t.Fatalf("selectTarget error = %v, want ErrDeviceNotFound", err)
		}
	})

	t.Run("missing override returns detailed error", func(t *testing.T) {
		override := "HID\\MISSING\\1"
		_, err := selectTarget([]deviceCandidate{touchscreen}, override)
		if !errors.Is(err, ErrDeviceNotFound) {
			t.Fatalf("selectTarget error = %v, want ErrDeviceNotFound", err)
		}
		if !strings.Contains(err.Error(), override) {
			t.Fatalf("error %q does not mention override instance ID", err.Error())
		}
	})
}
