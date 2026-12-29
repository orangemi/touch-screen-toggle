package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/orgmi/touch-screen-toggle-app/device"
	"github.com/orgmi/touch-screen-toggle-app/elevation"
)

type viewState struct {
	status  string
	detail  string
	busy    bool
	missing bool
}

type app struct {
	state  *ui.Signal[viewState]
	read   func() (device.Device, error)
	set    func(bool) error
	launch func(func())
	post   func(func())
}

var (
	page  = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(18), s.Padding(28))
	title = s.Of(s.FontSize(26), s.FontWeight(s.Bold))
	state = s.Of(s.FontSize(20), s.FontWeight(s.Bold))
	muted = s.TextColor(s.Palette.TextMuted)
)

func newApp() *app {
	return newAppWith(
		device.Read,
		elevation.RequestSetEnabled,
		func(fn func()) { go fn() },
		nil,
	)
}

func newAppWith(
	read func() (device.Device, error),
	set func(bool) error,
	launch func(func()),
	post func(func()),
) *app {
	return &app{
		state: ui.NewSignal(viewState{
			status: "正在读取触摸屏状态…",
			busy:   true,
		}),
		read:   read,
		set:    set,
		launch: launch,
		post:   post,
	}
}

func (a *app) bindWindow(win *mygo.Window) {
	a.post = win.Update
	a.refresh()
}

func (a *app) refresh() {
	a.state.Update(func(current viewState) viewState {
		current.status = "正在读取触摸屏状态…"
		current.detail = ""
		current.busy = true
		return current
	})
	a.launch(func() {
		device, err := a.read()
		a.post(func() {
			a.state.Set(stateAfterRead(a.state.Peek(), device, err))
		})
	})
}

func (a *app) setEnabled(enabled bool) {
	current := a.state.Peek()
	if current.busy || current.missing {
		return
	}

	current.busy = true
	current.detail = ""
	if enabled {
		current.status = "正在开启触摸屏…"
	} else {
		current.status = "正在关闭触摸屏…"
	}
	a.state.Set(current)

	a.launch(func() {
		setErr := a.set(enabled)
		currentDevice, readErr := a.read()
		a.post(func() {
			next := stateAfterRead(a.state.Peek(), currentDevice, readErr)
			switch {
			case setErr != nil && errors.Is(setErr, device.ErrDeviceNotFound):
				next.status = "找不到设备"
				next.detail = ""
				if setErr != device.ErrDeviceNotFound {
					next.detail = setErr.Error()
				}
				next.missing = true
			case setErr != nil && readErr != nil:
				next.detail = fmt.Sprintf("操作失败：%v；刷新状态失败：%v", setErr, readErr)
			case setErr != nil:
				next.detail = "操作失败：" + setErr.Error()
			case readErr != nil && !errors.Is(readErr, device.ErrDeviceNotFound):
				next.detail = "操作已完成，但刷新状态失败：" + readErr.Error()
			}
			a.state.Set(next)
		})
	})
}

func stateAfterRead(current viewState, found device.Device, err error) viewState {
	current.busy = false
	current.detail = ""
	if err != nil {
		if errors.Is(err, device.ErrDeviceNotFound) {
			current.status = "找不到设备"
			if err != device.ErrDeviceNotFound {
				current.detail = err.Error()
			}
			current.missing = true
			return current
		}
		current.status = "无法读取触摸屏状态"
		current.detail = err.Error()
		current.missing = false
		return current
	}

	current.missing = false
	if found.Enabled {
		current.status = "当前状态：已开启"
	} else {
		current.status = "当前状态：已关闭"
	}
	return current
}

func (a *app) view() {
	ui.Column().Style(page).Children(func() {
		ui.Text("触摸屏控制").Style(title)
		ui.Text(func() string { return a.state.Get().status }).Style(state)
		ui.Text(func() string { return a.state.Get().detail }).Style(muted)
		ui.Row().Style(s.Gap(12)).Children(func() {
			ui.Button("关闭触摸屏").
				Style(s.Width(150)).
				Disabled(func() bool {
					current := a.state.Get()
					return current.busy || current.missing
				}).
				OnClick(func() { a.setEnabled(false) })
			ui.PrimaryButton("开启触摸屏").
				Style(s.Width(150)).
				Disabled(func() bool {
					current := a.state.Get()
					return current.busy || current.missing
				}).
				OnClick(func() { a.setEnabled(true) })
		})
	})
}

func main() {
	if elevation.HandleChild(os.Args[1:]) {
		return
	}

	a := newApp()
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "Touchscreen Toggle",
			Width:     520,
			Height:    340,
			MinWidth:  440,
			MinHeight: 300,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		a.bindWindow(win)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
