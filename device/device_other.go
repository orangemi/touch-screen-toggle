//go:build !windows

package device

import "errors"

var ErrUnsupportedPlatform = errors.New("触摸屏设备控制仅支持 Windows")

func Read() (Device, error) {
	return Device{}, ErrUnsupportedPlatform
}

func SetEnabled(bool) error {
	return ErrUnsupportedPlatform
}
