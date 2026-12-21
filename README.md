# Window manager

This is the default window manager for AQUA.

Super WIP, many missing features!

![Screenshot](eyecandy/screenshot.png)

## Building

This requires [Bob the Builder](https://github.com/inobulles/bob):

```sh
bob build
```

Check the [dependencies section of the AQUA README](https://github.com/inobulles/aqua/tree/v4.0.0#dependencies) for which packages are needed on FreeBSD.

## Running

Simply:

```sh
bob run
```

## Releases

`scripts/release.sh` builds a self-extracting release (`wm-<version>-<platform>.bpk`), which bundles the WM and all the AQUA components it needs on FreeBSD.
It still requires AQUA's runtime dependencies to be installed:

```sh
pkg install \
	wayland seatd \
	vulkan-loader mesa-libs mesa-dri libdrm \
	libinput libxkbcommon libliftoff pixman
sysrc seatd_enable=YES
service seatd start
```

You can then simply run the release with:

```sh
./wm-v4.0.0-amd64-FreeBSD.bpk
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

## Getting transparency in Firefox

Move <https://github.com/QNetITQ/WaveFox>'s chrome directory files into your Firefox' chrome directory.
Go to <about:config> and set `browser.tabs.allow_transparent_browser`, and `WaveFox.VerticalTabs.OS.SystemTheme` to `true`.
If you wanna change the tint, change `#main-window`'s background colour in `modules/vertical_tabs/wavefox_main_window_and_subobjects.css`.
If you'd like the new tab page to be transparent too, add the following at the end of your `userChrome.css`:

```css
:root {
	--tabpanel-background-color: transparent !important;
}
```

It is fucking insane this is so difficult on Firefox.
