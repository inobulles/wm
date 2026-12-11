# Window manager

This is the default window manager for AQUA.

Super WIP, many missing features!

## Building

This requires [Bob the Builder](https://github.com/inobulles/bob):

```sh
bob build
```

Building the `wgpu-native` dependency also requires a recent Rust toolchain (Cargo 1.78 or newer).
Distro packages are often too old (e.g. Ubuntu 24.04 ships Cargo 1.75), so you may need to install it with [rustup](https://rustup.rs) instead.

Note that, at the moment, all paths are hardcoded to my local paths.
In the future, these will point to the respective directories in the [AQUA monorepo](https://github.com/inobulles/aqua).

## Running

Simply:

```sh
bob run
```

## Keyboard shortcuts

Super is the Meta key when running natively, and the Alt key when nested in another compositor.

| Shortcut                | Action                            |
|-------------------------|-----------------------------------|
| Super+T                 | Launch terminal emulator (kitty). |
| Super+B                 | Launch browser (Firefox).         |
| Super+Q                 | Close the focused window.         |
| Ctrl+Shift+Super+Escape | Exit the WM.                      |

## Interacting with the WM

Most window interactions are initiated when holding the Super key.
To move a window, you hold the Super key, and click anywhere on a window to drag it somewhere else.
Resizing works similarly, except you click near a corner or an edge of a window.
Most operations can be cancelled by pressing ESC.

## Hardware cursors

By default, the cursor is drawn on the hardware cursor plane if supported.
To force a software cursor instead, set `WM_FORCE_SW_CURSOR`:

```sh
WM_FORCE_SW_CURSOR=1 bob run
```
