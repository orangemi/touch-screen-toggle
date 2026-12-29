package elevation

import "testing"

func TestParseChildArgs(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantOK     bool
		wantEnable bool
		wantID     string
	}{
		{name: "enable", args: []string{"--touchscreen-action=enable"}, wantOK: true, wantEnable: true},
		{name: "disable", args: []string{"--touchscreen-action=disable"}, wantOK: true},
		{
			name:       "enable with instance id",
			args:       []string{"--touchscreen-action=enable", "--touchscreen-instance-id=HID\\VEN_8086&DEV_E448&COL01\\4&1&0"},
			wantOK:     true,
			wantEnable: true,
			wantID:     "HID\\VEN_8086&DEV_E448&COL01\\4&1&0",
		},
		{
			name:   "instance id before action",
			args:   []string{"--touchscreen-instance-id=HID\\TEST", "--touchscreen-action=disable"},
			wantOK: true,
			wantID: "HID\\TEST",
		},
		{name: "no args"},
		{name: "empty arg", args: []string{""}},
		{name: "unknown action", args: []string{"--touchscreen-action=toggle"}},
		{name: "unknown argument", args: []string{"--touchscreen-action=enable", "--other=1"}},
		{name: "duplicate action", args: []string{"--touchscreen-action=enable", "--touchscreen-action=disable"}},
		{name: "duplicate instance id", args: []string{"--touchscreen-action=enable", "--touchscreen-instance-id=A", "--touchscreen-instance-id=B"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseChildArgs(tt.args)
			if ok != tt.wantOK {
				t.Fatalf("parseChildArgs(%q) ok = %v, want %v", tt.args, ok, tt.wantOK)
			}
			if !ok {
				return
			}
			if got.enable != tt.wantEnable {
				t.Errorf("parseChildArgs(%q) enable = %v, want %v", tt.args, got.enable, tt.wantEnable)
			}
			if got.instanceID != tt.wantID {
				t.Errorf("parseChildArgs(%q) instanceID = %q, want %q", tt.args, got.instanceID, tt.wantID)
			}
		})
	}
}
