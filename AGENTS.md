This the AQUA window manager prototype.

It uses AQUA sources, found in ~/aqua/aqua.
These sources have the code for the "VDEVs" (basically glorified libraries), notably those for the WM (vdev/wm) and UI (vdev/ui).
The WM VDEV depends on a few extensions over wlroots, which can be found in ~/aqua/wlroots.

It uses Bob to build:

bob run

And you can enable extra logging if you so wish:

UMBER_LVL=aquabsd.black.wm*=i bob run

(Example for enabling info logging for the WM device; see all options in ~/random/umber)

It's fine to `bob run` it yourself to test: it'll run nested inside whatever compositor you're running under (which may well be another instance of this WM, running natively on DRM), so it won't take over the display.

If you need to open a window to test things out, you can use kitty:

WAYLAND_DISPLAY=wayland-0 kitty
