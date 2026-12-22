#!/bin/sh
set -eu

here=$(cd "$(dirname "$0")" && pwd)
output=${2:-out}
version=${1#v}
case $version in
[0-9]*) ;;
*) version=0.0.0~dev ;;
esac

staging=$(mktemp -d)
trap 'rm -rf -- "${staging:?}"' EXIT
chmod 755 "$staging"

install -D -m 755 "$here/gld" "$staging/usr/bin/gld"
mkdir "$staging/DEBIAN"
cat >"$staging/DEBIAN/control" <<CONTROL
Package: gld-wrapper
Version: $version
Architecture: all
Maintainer: Sat0r <https://github.com/54tor/glaude-code/issues>
Depends: bash, ca-certificates, curl
Recommends: tmux
Section: devel
Priority: optional
Homepage: https://github.com/54tor/glaude-code
Description: Glaude Code, interface web de Claude Code (installateur)
 Télécharge le binaire gld de la dernière release et le tient à jour.
 Claude Code s'installe à part.
CONTROL

mkdir -p "$output"
dpkg-deb --root-owner-group --build "$staging" "$output/gld-wrapper_${version}_all.deb"
