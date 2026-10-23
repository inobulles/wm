# Window manager

This is the default window manager for AQUA.

Super WIP, nothing is actually implemented currently!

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
