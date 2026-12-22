#!/bin/sh
set -u

here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf -- "${work:?}"' EXIT

mkdir -p "$work/bin" "$work/releases/v1" "$work/releases/v2"

cat >"$work/bin/dpkg" <<'EOF'
#!/bin/sh
echo "${FAKE_ARCH:-amd64}"
EOF

cat >"$work/bin/curl" <<'EOF'
#!/bin/sh
for argument; do
	case $argument in
	https://*) url=$argument ;;
	esac
done
[ -n "${OFFLINE:-}" ] && exit 6
echo "$url" >>"$WORK/curl.log"
case $url in
*/releases/latest)
	printf 'HTTP/2 302\r\nlocation: https://github.com/54tor/glaude-code/releases%s\r\n\r\n' "$REDIRECT"
	;;
*)
	while [ "$1" != -o ]; do shift; done
	cp "$WORK/releases/${url#*/releases/download/}" "$2"
	;;
esac
EOF
chmod +x "$work/bin/dpkg" "$work/bin/curl"

make_release() {
	printf '#!/bin/sh\nprintf "%s:%%s|" "$@"\n' "$1" >"$work/releases/$1/gld-linux-amd64"
	(cd "$work/releases/$1" && sha256sum gld-linux-amd64 >SHA256SUMS)
}
make_release v1
make_release v2

export WORK="$work" HOME="$work/home" PATH="$work/bin:$PATH" REDIRECT=/tag/v1
unset XDG_DATA_HOME
data="$work/home/.local/share/gld-wrapper"
failures=0

check() {
	[ "$2" = "$3" ] && return
	echo "ÉCHEC $1 : attendu « $2 », obtenu « $3 »"
	failures=$((failures + 1))
}

run() { sh "$here/gld" "$@" 2>"$work/stderr"; }

check "première installation" "v1:web|" "$(run web)"
check "version notée" "v1" "$(cat "$data/version")"

REDIRECT=/tag/v2
check "nouvelle release" "v2:|" "$(run)"

check "hors ligne avec binaire" "v2:web|" "$(OFFLINE=1 run web)"
check "hors ligne : avertissement" "1" "$(grep -c 'mise à jour impossible' "$work/stderr")"

HOME="$work/empty" OFFLINE=1 run >/dev/null && code=0 || code=1
check "hors ligne sans binaire" "1" "$code"

REDIRECT=/tag/v1
echo corrompu >>"$work/releases/v1/gld-linux-amd64"
check "somme fausse" "v2:web|" "$(run web)"
check "somme fausse : aucun reste" "gld version" "$(find "$data" -mindepth 1 -printf '%f\n' | sort | tr '\n' ' ' | sed 's/ $//')"

: >"$work/curl.log"
REDIRECT=""
check "dépôt sans release" "v2:web|" "$(run web)"
check "dépôt sans release : aucun téléchargement" "1" "$(wc -l <"$work/curl.log")"

: >"$work/curl.log"
run --version >/dev/null
run user list >/dev/null
run web --version >/dev/null
run --help >/dev/null
run -h >/dev/null
check "sous-commandes sans réseau" "0" "$(wc -l <"$work/curl.log")"

check "argument avec espace" "v2:--listen|v2:a b|" "$(OFFLINE=1 run --listen "a b")"

mkdir -p "$work/blocked/.local/share" "$work/cwd"
: >"$work/blocked/.local/share/gld-wrapper"
(cd "$work/cwd" && HOME="$work/blocked" REDIRECT=/tag/v2 run >/dev/null)
check "dossier impossible : rien écrit ailleurs" "" "$(ls -A "$work/cwd")"

printf '#!/bin/sh\nexit 1\n' >"$work/bin/mv"
chmod +x "$work/bin/mv"
echo v0 >"$data/version"
REDIRECT=/tag/v2 run >/dev/null
check "remplacement impossible : version inchangée" "v0" "$(cat "$data/version")"
rm -f -- "${work:?}/bin/mv"

HOME="$work/empty" FAKE_ARCH=mips64el run >/dev/null && code=0 || code=1
check "architecture inconnue" "1" "$code"

[ "$failures" -eq 0 ] && echo ok
