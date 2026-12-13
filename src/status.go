// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2025-2026 Aymeric Wibo

package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	aqua "github.com/inobulles/aqua/lib/bindings/go"
)

const STATUS_BAR_Y = 10
const STATUS_BAR_HEIGHT = 40
const STATUS_BAR_WIDTH_FRAC = 0.3

var status_bar_tint = [4]byte{20, 20, 20, 120}

type Status struct {
	div  *aqua.UiElem
	text *aqua.UiElem
	str  string

	temp atomic.Pointer[string]
}

func init_status(root *aqua.UiElem) *Status {
	div := root.AddDiv("")

	div.SetAttr("abs", true)
	div.SetAttr("abs.anchor_x", float32(0.5))
	div.SetAttr("abs.anchor_y", float32(0))
	div.SetAttr("abs.x", aqua.UiDim{}.ParentFrac(0.5))
	div.SetAttr("abs.y", aqua.UiDim{}.Pixels(STATUS_BAR_Y))
	div.SetAttr("min_w", aqua.UiDim{}.ParentFrac(STATUS_BAR_WIDTH_FRAC))
	div.SetAttr("min_h", aqua.UiDim{}.Pixels(STATUS_BAR_HEIGHT))

	// XXX Disabling shadows for now, as the offset currently means it is completely outside of the status div.

	div.SetAttr("frost", true)
	div.SetAttr("shadow", float32(0))
	div.SetAttr("bg", aqua.UiRaster{
		XRes: 1,
		YRes: 1,
		Data: status_bar_tint[:],
	})

	s := &Status{div: div}
	go s.poll_temp()

	return s
}

// TODO This is only called when a frame is drawn, so the time freezes while the WM is idle, which is handy for seeing when it updates.
// Eventually, we'll wanna schedule a frame every second.

func (s *Status) update() {
	str := s.get_str()

	if str == s.str {
		return
	}

	// TODO Text elements can't be modified, so recreate the text whenever it changes.

	if s.text != nil {
		s.text.Rem()
	}

	s.str = str
	s.text = s.div.AddText("text.paragraph", str)

	// Children aren't positioned relative to their parent, so this is in screen space.

	s.text.SetAttr("abs", true)
	s.text.SetAttr("abs.anchor_x", float32(0.5))
	s.text.SetAttr("abs.anchor_y", float32(0.5))
	s.text.SetAttr("abs.x", aqua.UiDim{}.ParentFrac(0.5))
	s.text.SetAttr("abs.y", aqua.UiDim{}.Pixels(STATUS_BAR_Y+STATUS_BAR_HEIGHT/2))
}

// sys/dev/acpica/acpiio.h

const (
	ACPI_BATT_STAT_DISCHARG = 1 << 0
	ACPI_BATT_STAT_CHARGING = 1 << 1
)

func get_bat_str() string {
	life, err := syscall.SysctlUint32("hw.acpi.battery.life")
	if err != nil {
		return "No battery"
	}

	state, err := syscall.SysctlUint32("hw.acpi.battery.state")
	if err != nil {
		return "No battery"
	}

	state_str := "not charging"

	if state&ACPI_BATT_STAT_CHARGING != 0 {
		state_str = "charging"
	} else if state&ACPI_BATT_STAT_DISCHARG != 0 {
		state_str = "discharging"
	}

	return fmt.Sprintf("%d%% (%s)", life, state_str)
}

func get_temp_str() string {
	client := http.Client{Timeout: 10 * time.Second}

	// wttr.in works out the location from our IP.

	resp, err := client.Get("https://wttr.in/?format=%t")
	if err != nil {
		return "no network"
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK {
		return "no network"
	}

	return strings.TrimSpace(string(body))
}

func (s *Status) poll_temp() {
	for {
		temp := get_temp_str()
		s.temp.Store(&temp)
		time.Sleep(10 * time.Minute)
	}
}

func (s *Status) get_str() string {
	str := time.Now().Format("15:04:05 • 2 Jan 2006") + " • " + get_bat_str()

	if temp := s.temp.Load(); temp != nil {
		str += " • " + *temp
	}

	return str
}
