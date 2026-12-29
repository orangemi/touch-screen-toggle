package device

import "testing"

func TestMatchesTargetOnlyMatchesExactHIDTouchscreen(t *testing.T) {
	tests := []struct {
		name      string
		className string
		device    string
		want      bool
	}{
		{name: "target", className: "HIDClass", device: TargetName, want: true},
		{name: "trimmed target", className: " HIDClass ", device: " " + TargetName + " ", want: true},
		{name: "touchpad", className: "HIDClass", device: "HID-compliant touch pad"},
		{name: "precision touchpad", className: "HIDClass", device: "Precision Touchpad"},
		{name: "same name outside HID class", className: "Mouse", device: TargetName},
		{name: "partial name", className: "HIDClass", device: "HID-compliant touch"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matchesTarget(tt.className, tt.device); got != tt.want {
				t.Fatalf("matchesTarget(%q, %q) = %v, want %v", tt.className, tt.device, got, tt.want)
			}
		})
	}
}
