// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"fmt"
	"syscall"
)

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
