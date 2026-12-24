#!/bin/sh
# Installe les dépendances de /deps en root, puis lance la commande sous l'UID de l'hôte.
set -eu

uid=${GLD_UID:-1000}
gid=${GLD_GID:-1000}
deps=/deps

# Les listes peuvent venir d'un éditeur Windows et porter des commentaires.
packages_in() {
	[ -f "$1" ] || return 0
	tr -d '\r' <"$1" | sed 's/#.*//'
}

install_packages() {
	if command -v apt-get >/dev/null; then
		packages=$(packages_in "$deps/packages.apt")
		printf %s "$packages" | grep -q "[^[:space:]]" || return 0
		apt-get update
		# shellcheck disable=SC2086 # un mot par paquet
		apt-get install -y --no-install-recommends $packages
	else
		packages=$(packages_in "$deps/packages.apk")
		printf %s "$packages" | grep -q "[^[:space:]]" || return 0
		# shellcheck disable=SC2086
		apk add --no-cache $packages
	fi
}

install_packages
[ ! -f "$deps/setup.sh" ] || sh "$deps/setup.sh"

# claude et ssh exigent une entrée passwd pour l'UID.
getent group "$gid" >/dev/null || groupadd -g "$gid" gld
getent passwd "$uid" >/dev/null || useradd -u "$uid" -g "$gid" -d "$HOME" -M -s /bin/bash gld

# Docker crée en root les parents des montages.
mkdir -p "$HOME/.config" "$HOME/.local/bin"
chown "$uid:$gid" "$HOME" "$HOME/.config" "$HOME/.local" "$HOME/.local/bin"

# Les hooks de session appellent gld par ce chemin ; un fichier déjà là (HOME monté) est gardé.
hook_binary=$HOME/.local/bin/gld-web
[ -e "$hook_binary" ] || [ -L "$hook_binary" ] || ln -s /usr/local/bin/gld "$hook_binary"

exec setpriv --reuid "$uid" --regid "$gid" --init-groups "$@"
