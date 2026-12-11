#!/bin/sh
# packaging/bump.sh VERSION [TARBALL]
#
# Points the Homebrew formula and the AUR PKGBUILD at release vVERSION: its
# source tarball's URL and sha256, then regenerates the AUR's .SRCINFO.
# Run it after the release is on GitHub. TARBALL checksums a local file
# instead of downloading (for trying the packages before a release).
set -eu

v=${1:?usage: packaging/bump.sh VERSION [TARBALL]}
v=${v#v}
here=$(cd "$(dirname "$0")" && pwd)
url="https://github.com/marbris/tutor/archive/refs/tags/v$v.tar.gz"

if [ $# -ge 2 ]; then
	sum=$(sha256sum "$2" | cut -d' ' -f1)
else
	sum=$(curl -fsSL "$url" | sha256sum | cut -d' ' -f1)
fi

sed -i \
	-e "s|^  url \".*\"|  url \"$url\"|" \
	-e "s|^  sha256 \".*\"|  sha256 \"$sum\"|" \
	"$here/homebrew/ttr.rb"
sed -i \
	-e "s|^pkgver=.*|pkgver=$v|" \
	-e "s|^pkgrel=.*|pkgrel=1|" \
	-e "s|^sha256sums=.*|sha256sums=('$sum')|" \
	"$here/aur/PKGBUILD"
(cd "$here/aur" && makepkg --printsrcinfo > .SRCINFO)

echo "v$v  sha256 $sum"
echo "Next: copy homebrew/ttr.rb to the tap's Formula/, and aur/PKGBUILD and aur/.SRCINFO to the AUR clone; commit and push each."
