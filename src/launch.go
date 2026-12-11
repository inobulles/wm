// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"os"
	"os/exec"
	"unsafe"
)

func launch(app string) {
	name := C.CString("WAYLAND_DISPLAY")
	defer C.free(unsafe.Pointer(name))

	cmd := exec.Command(app)
	cmd.Env = append(os.Environ(), "WAYLAND_DISPLAY="+C.GoString(C.getenv(name)))

	// Firefox hardcodes CSD on Wayland and ignores both xdg-decoration and the KDE server decoration protocol, so we have to tell it through its own override that we draw decorations.

	cmd.Env = append(cmd.Env, "MOZ_GTK_TITLEBAR_DECORATION=system")

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to launch %s: %v\n", app, err)
		return
	}

	// Reap the child when it exits so it doesn't linger as a zombie.

	go cmd.Wait()
}
