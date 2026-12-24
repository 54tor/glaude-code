#!/bin/sh
# Installe les dépendances de /deps en root, puis lance la commande sous l'UID du dossier personnel monté.
set -eu

# Le propriétaire du point de montage est l'utilisateur de l'hôte ; il ne peut pas être remplacé depuis le conteneur.
uid=$(stat -c %u "$HOME")
gid=$(stat -c %g "$HOME")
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

# Les hooks de session appellent gld par ce chemin ; créé sous l'UID cible, un fichier déjà là est gardé.
# shellcheck disable=SC2016 # $HOME est développé par le shell cible
setpriv --reuid "$uid" --regid "$gid" --init-groups sh -c '
	hook_binary=$HOME/.local/bin/gld-web
	mkdir -p "$HOME/.local/bin" || exit
	[ -e "$hook_binary" ] || [ -L "$hook_binary" ] || ln -s /usr/local/bin/gld "$hook_binary"
' || echo "entrypoint: lien gld-web non créé, hooks de session inactifs" >&2

exec setpriv --reuid "$uid" --regid "$gid" --init-groups "$@"
