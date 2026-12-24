#!/usr/bin/env bash
# Test de bout en bout de l'image de gld : bash docker/test.sh <debian|alpine>
# Aucun fichier n'est supprimé : le dossier temporaire reste dans $TMPDIR.
set -euo pipefail

base=${1:?usage: docker/test.sh <debian|alpine>}
cd "$(dirname "$0")/.."
image=gld-test:$base
dockerfile=docker/Dockerfile.$base
container=gld-test-$base-$$
missing_container=$container-absent
refused_container=$container-refuse
token=jeton-de-test-0123456789abcdef
uid=1234
work=$(mktemp -d)
home=$work/home/u

as_root() {
	docker run --rm -v "$work:/work" --entrypoint sh "$image" -c "$1"
}

stop_containers() {
	docker stop "$container" "$missing_container" "$refused_container" >/dev/null 2>&1 || true
	docker rm "$container" "$missing_container" "$refused_container" >/dev/null 2>&1 || true
}
trap stop_containers EXIT

fail() {
	echo "ECHEC : $1" >&2
	docker logs "$container" 2>&1 | tail -30 >&2 || true
	exit 1
}

run_args=(
	-e "HOME=$home" -e "GLD_WEB_TOKEN=$token"
	-v "$home:$home" -v "$work/deps:/deps:ro"
)

docker build -f "$dockerfile" -t "$image" .

docker build -q -f - . >/dev/null <<-'CONTEXT' || fail "des clés *.pem entrent dans le contexte de build"
	FROM debian:stable-slim
	COPY . /ctx
	RUN test -z "$(find /ctx -name '*.pem')"
CONTEXT

mkdir -p "$home/.claude" "$home/.config/gld" "$work/deps"
chmod 755 "$work" "$work/home"
chmod 700 "$home/.config/gld"
echo '{}' >"$home/.claude.json"
printf '# commentaire\n\njq\r\n' >"$work/deps/packages.apt"
cp "$work/deps/packages.apt" "$work/deps/packages.apk"
# shellcheck disable=SC2016 # $HOME est développé par setup.sh
echo 'echo "$HOME" >/setup-ran' >"$work/deps/setup.sh"
as_root "chown -R $uid:$uid /work/home && chown root:root /work/deps/* && chmod 644 /work/deps/*"

docker run -d --name "$container" -p 127.0.0.1::8799 "${run_args[@]}" "$image" >/dev/null
address=$(docker port "$container" 8799)

status() {
	curl -s -o /dev/null -w '%{http_code}' "$@" || true
}

for _ in $(seq 120); do
	[ "$(status "http://$address/")" != 000 ] && break
	sleep 1
done

[ "$(status "http://$address/")" != 000 ] || fail "gld ne répond pas"
[ "$(status "http://$address/v1/state")" = 401 ] || fail "API servie sans jeton"
[ "$(status -L -c "$work/jar" -b "$work/jar" "http://$address/?token=$token")" = 200 ] && [ "$(status -b "$work/jar" "http://$address/v1/state")" = 200 ] || fail "jeton refusé"
docker exec "$container" jq --version || fail "paquet de la liste absent"
[ "$(docker exec "$container" cat /setup-ran)" = /root ] || fail "setup.sh non exécuté, ou avec la configuration de l'utilisateur"
docker exec "$container" tmux -V || fail "tmux absent"
grep -q 'Claude Code' <<<"$(docker exec "$container" claude --version)" || fail "claude absent"
[ "$(docker exec "$container" stat -c %u /proc/1)" = "$uid" ] || fail "gld ne tourne pas avec l'UID du montage"
docker exec -u "$uid" -e "HOME=$home" "$container" claude mcp add --scope user sonde -- true || fail "claude mcp add"
as_root "grep -q sonde /work/home/u/.claude.json" || fail "l'écriture de .claude.json n'arrive pas sur l'hôte"
[ "$(stat -c %u "$home/.claude.json")" = "$uid" ] || fail ".claude.json a changé de propriétaire"
as_root "echo '{\"depuisHote\":1}' >/work/home/u/.claude.json.neuf && chown $uid:$uid /work/home/u/.claude.json.neuf && mv /work/home/u/.claude.json.neuf /work/home/u/.claude.json"
docker exec "$container" grep -q depuisHote "$home/.claude.json" || fail ".claude.json remplacé sur l'hôte invisible dans le conteneur"
docker exec -u "$uid" "$container" test -x "$home/.local/bin/gld-web" || fail "les hooks de session n'ont pas de gld-web"
[ "$(status -b "$work/jar" -H 'Content-Type: application/json' -d "{\"cwd\":\"$home\",\"prompt\":\"bonjour\"}" "http://$address/v1/sessions")" = 201 ] || fail "ouverture de session refusée"
docker exec -u "$uid" "$container" tmux ls || fail "aucune session tmux"
docker exec -u "$uid" "$container" sh -c "mv '$home/.local' '$home/.local.ancien' && ln -s /usr/share '$home/.local'"
as_root 'mkdir /work/home/u/dossier-root'
docker exec -u "$uid" "$container" sh -c "mv '$home/.claude' '$home/.claude.ancien' && mv '$home/dossier-root' '$home/.claude'"
docker restart "$container" >/dev/null
for _ in $(seq 120); do
	[ "$(docker exec "$container" stat -c %u /proc/1 2>/dev/null)" = "$uid" ] && break
	sleep 1
done
[ "$(docker exec "$container" stat -c %u /proc/1)" = "$uid" ] || fail "après modification du HOME, gld ne redémarre pas sous le même utilisateur"
[ "$(docker exec "$container" stat -c %u /usr/share)" = 0 ] || fail "root a suivi un lien posé par l'utilisateur"
docker stop "$container" >/dev/null

refuses_deps() {
	docker rm "$refused_container" >/dev/null 2>&1 || true
	if timeout 60 docker run --name "$refused_container" "${run_args[@]}" "$image" true >"$work/refused.log" 2>&1; then
		fail "$1 est accepté"
	fi
	grep -q 'docker/deps/.* refusé' "$work/refused.log" || fail "les logs n'expliquent pas le refus : $1"
}
as_root "chown $uid /work/deps/setup.sh"
refuses_deps "un setup.sh de l'utilisateur"
as_root "chown root /work/deps/setup.sh && chmod 646 /work/deps/setup.sh"
refuses_deps "un setup.sh modifiable par tous"
as_root "chmod 664 /work/deps/setup.sh"
refuses_deps "un setup.sh modifiable par son groupe"
as_root "chmod 644 /work/deps/setup.sh && mv /work/deps/setup.sh /work/deps/ailleurs && ln -s ailleurs /work/deps/setup.sh"
refuses_deps "un setup.sh symbolique"
as_root "rm /work/deps/setup.sh && chown $uid /work/deps/packages.apt /work/deps/packages.apk"
refuses_deps "une liste de paquets de l'utilisateur"

as_root "cd /work/deps && chown root packages.apt packages.apk && echo paquet-qui-nexiste-pas | tee packages.apt >packages.apk"
if timeout 300 docker run --name "$missing_container" "${run_args[@]}" "$image" >"$work/missing.log" 2>&1; then
	fail "un paquet inexistant ne stoppe pas le conteneur"
fi
grep -q 'paquet-qui-nexiste-pas' "$work/missing.log" || fail "les logs ne nomment pas le paquet absent"

echo "OK : $base"
