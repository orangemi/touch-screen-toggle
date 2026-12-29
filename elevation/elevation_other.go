//go:build !windows

package elevation

import "errors"

func RequestSetEnabled(bool) error {
	return errors.New("触摸屏设备控制仅支持 Windows")
}

func HandleChild([]string) bool {
	return false
}
