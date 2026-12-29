package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/orgmi/touch-screen-toggle-app/device"
)

func TestViewShowsDeviceStatusAndActions(t *testing.T) {
	a := newAppWith(
		func() (device.Device, error) { return device.Device{Enabled: false}, nil },
		func(bool) error { return nil },
		func(fn func()) { fn() },
		func(fn func()) { fn() },
	)
	a.state.Set(stateAfterRead(a.state.Peek(), device.Device{Enabled: false}, nil))

	tester := ui.NewTester(a.view, 520, 340)
	defer tester.Close()

	if !tester.HasText("当前状态：已关闭") {
		t.Fatalf("expected disabled touchscreen status, got %q", tester.Texts())
	}
	if !tester.HasText("开启触摸屏") || !tester.HasText("关闭触摸屏") {
		t.Fatalf("expected both actions, got %q", tester.Texts())
	}
	if untracked := tester.Untracked(); len(untracked) > 0 {
		t.Fatalf("view has untracked signal reads: %v", untracked)
	}
}

func TestMissingDeviceDetailSurvivesWrappedError(t *testing.T) {
	err := fmt.Errorf("%w：未找到指定的设备实例 HID\\TEST", device.ErrDeviceNotFound)
	state := stateAfterRead(viewState{}, device.Device{}, err)
	if state.status != "找不到设备" {
		t.Fatalf("status = %q, want 找不到设备", state.status)
	}
	if state.detail != err.Error() {
		t.Fatalf("detail = %q, want %q", state.detail, err.Error())
	}
	if !state.missing {
		t.Fatal("expected missing to be true")
	}
}

func TestViewDisablesActionsWhenDeviceIsMissing(t *testing.T) {
	calls := 0
	a := newAppWith(
		func() (device.Device, error) { return device.Device{}, device.ErrDeviceNotFound },
		func(bool) error { calls++; return nil },
		func(fn func()) { fn() },
		func(fn func()) { fn() },
	)
	a.state.Set(stateAfterRead(a.state.Peek(), device.Device{}, device.ErrDeviceNotFound))

	tester := ui.NewTester(a.view, 520, 340)
	defer tester.Close()

	if !tester.HasText("找不到设备") {
		t.Fatalf("expected missing-device status, got %q", tester.Texts())
	}
	if err := tester.Click("开启触摸屏"); err != nil {
		t.Fatalf("click disabled action: %v", err)
	}
	if calls != 0 {
		t.Fatalf("device operation called %d times for a missing device", calls)
	}
}

func TestActionUpdatesStatusAndReportsFailure(t *testing.T) {
	setErr := errors.New("权限不足")
	a := newAppWith(
		func() (device.Device, error) { return device.Device{Enabled: false}, nil },
		func(bool) error { return setErr },
		func(fn func()) { fn() },
		func(fn func()) { fn() },
	)
	a.state.Set(stateAfterRead(a.state.Peek(), device.Device{Enabled: false}, nil))

	tester := ui.NewTester(a.view, 520, 340)
	defer tester.Close()

	if err := tester.Click("开启触摸屏"); err != nil {
		t.Fatal(err)
	}
	current := a.state.Peek()
	if current.status != "当前状态：已关闭" {
		t.Errorf("status after failed operation = %q", current.status)
	}
	if current.detail != "操作失败：权限不足" {
		t.Errorf("failure detail = %q", current.detail)
	}
	if !tester.HasText(current.detail) {
		t.Errorf("view did not show operation error: %q", tester.Texts())
	}
}

func TestSuccessfulActionRefreshesStatus(t *testing.T) {
	enabled := false
	a := newAppWith(
		func() (device.Device, error) { return device.Device{Enabled: enabled}, nil },
		func(value bool) error { enabled = value; return nil },
		func(fn func()) { fn() },
		func(fn func()) { fn() },
	)
	a.state.Set(stateAfterRead(a.state.Peek(), device.Device{Enabled: false}, nil))

	tester := ui.NewTester(a.view, 520, 340)
	defer tester.Close()

	if err := tester.Click("开启触摸屏"); err != nil {
		t.Fatal(err)
	}
	current := a.state.Peek()
	if current.status != "当前状态：已开启" {
		t.Errorf("status after successful operation = %q", current.status)
	}
	if current.detail != "" {
		t.Errorf("unexpected operation detail: %q", current.detail)
	}
}
