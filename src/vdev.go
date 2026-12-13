// This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
// Copyright (c) 2026 Aymeric Wibo

package main

import (
	"fmt"

	aqua "github.com/inobulles/aqua/lib/bindings/go"
)

func find_vdev(kind string, iter *aqua.VdevIter) *aqua.VdevDescr {
	var found *aqua.VdevDescr

	for vdev := iter.Next(); vdev != nil; vdev = iter.Next() {
		fmt.Printf("Found %s VDEV: %s (\"%s\", from \"%s\").\n", kind, vdev.Spec, vdev.Human, vdev.VdriverHuman)

		if found == nil {
			found = vdev
		}
	}

	if found == nil {
		panic(fmt.Sprintf("No %s VDEV found.", kind))
	}

	return found
}
