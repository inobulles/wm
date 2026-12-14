#!/bin/sh
# This Source Form is subject to the terms of the AQUA Software License, v. 1.0.
# Copyright (c) 2026 Aymeric Wibo

# Build a self-extracting release of the WM (shell stub with tar.xz payload on the end).
# XXX I would like this to be a proper Bob thing (BPK) in the end.

set -eu

cd "$(dirname "$0")/.."

PLATFORM=amd64-FreeBSD
PREFIX=.bob/$PLATFORM/prefix
VERSION=v4.0.0
OUT=${1:-wm-$VERSION-$PLATFORM.bpk}

bob build

if [ $PLATFORM != "$(basename $(ls .bob))" ]; then
	echo "Doesn't support this platform yet."
	exit 1
fi

STAGING=$(mktemp -d)
trap 'rm -rf "$STAGING"' EXIT

mkdir -p "$STAGING/bin" "$STAGING/lib" "$STAGING/share"
cp "$PREFIX/bin/wm" "$STAGING/bin"
cp -P "$PREFIX"/lib/*.so* "$STAGING/lib"
cp -R "$PREFIX/lib/vdriver" "$STAGING/lib"
cp -R "$PREFIX/share/aqua" "$STAGING/share"
find "$STAGING/bin" "$STAGING/lib" -type f -exec strip {} +

cp wp.jpg "$STAGING"

tar -cJf "$STAGING.tar.xz" -C "$STAGING" .
HASH=$(sha256sum "$STAGING.tar.xz" 2>/dev/null || sha256 -q "$STAGING.tar.xz")
HASH=$(echo "$HASH" | cut -c1-16)

cat > "$OUT" <<EOF
#!/bin/sh
set -eu

DIR=\${TMPDIR:-/tmp}/aqua-wm-$HASH

if [ ! -d "\$DIR" ]; then
	TMP=\$(mktemp -d "\$DIR.XXXXXX")
	tail -n +\$(awk '/^__PAYLOAD__\$/ { print NR + 1; exit }' "\$0") "\$0" | tar -xJf - -C "\$TMP"
	mv "\$TMP" "\$DIR" 2>/dev/null || rm -rf "\$TMP"
fi

cd "\$DIR"
export AQUA_ASSETS_PATH=\$DIR/share/aqua
LD_LIBRARY_PATH=\$DIR/lib\${LD_LIBRARY_PATH:+:\$LD_LIBRARY_PATH} exec "\$DIR/bin/wm" "\$@"
__PAYLOAD__
EOF

cat "$STAGING.tar.xz" >> "$OUT"
rm "$STAGING.tar.xz"
chmod +x "$OUT"

echo "Created $OUT ($(ls -lh "$OUT" | awk '{ print $5 }'))."
