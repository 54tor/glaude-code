#!/bin/sh
# Installe les dépendances de /deps en root, puis lance la commande sous l'UID du dossier personnel monté.
set -eu

# Le propriétaire du point de montage est l'utilisateur de l'hôte ; il ne peut pas être remplacé depuis le conteneur.
uid=$(stat -c %u "$HOME")
gid=$(stat -c %g "$HOME")
deps=/deps
trusted=$(mktemp -d)

# /deps est souvent dans le dossier personnel monté : un fichier que son propriétaire peut écrire donnerait root à une session Claude.
# Propriétaire, droits et contenu viennent du même descripteur : le fichier ne peut pas être échangé entre le contrôle et la lecture.
take_root_file() {
	[ -e "$deps/$1" ] || [ -L "$deps/$1" ] || return 0
	exec 3<"$deps/$1"
	case $(stat -Lc '%u %A' /proc/self/fd/3) in
	"0 -"????-??-*) only_root_writes=yes ;;
	*) only_root_writes=no ;;
	esac
	# « install » crée un nouveau fichier : un chown laisserait écrire un processus qui a déjà ouvert l'ancien.
	if [ -L "$deps/$1" ] || [ "$only_root_writes" = no ]; then
		echo "entrypoint: docker/deps/$1 refusé, il serait exécuté en root. Lancez « sudo install -m 644 <votre fichier> docker/deps/$1 », puis relisez docker/deps/$1 avant de redémarrer" >&2
		exit 1
	fi
	cat <&3 >"$trusted/$1"
	exec 3<&-
}

# Les listes peuvent venir d'un éditeur Windows et porter des commentaires.
packages_in() {
	[ -f "$1" ] || return 0
	tr -d '\r' <"$1" | sed 's/#.*//'
}

install_packages() {
	if command -v apt-get >/dev/null; then
		packages=$(packages_in "$trusted/packages.apt")
		printf %s "$packages" | grep -q "[^[:space:]]" || return 0
		apt-get update
		# shellcheck disable=SC2086 # un mot par paquet
		apt-get install -y --no-install-recommends $packages
	else
		packages=$(packages_in "$trusted/packages.apk")
		printf %s "$packages" | grep -q "[^[:space:]]" || return 0
		# shellcheck disable=SC2086
		apk add --no-cache $packages
	fi
}

for deps_file in packages.apt packages.apk setup.sh; do
	take_root_file "$deps_file"
done
# HOME de root : git, npm ou pip liraient sinon, en root, la configuration écrite par l'utilisateur.
user_home=$HOME
export HOME=/root
install_packages
[ ! -f "$trusted/setup.sh" ] || sh "$trusted/setup.sh"
export HOME="$user_home"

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
