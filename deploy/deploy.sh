#!/usr/bin/env bash
# deploy.sh tests Roundtrip, builds it for the Pi, installs it there and checks
# that it answers. Run it with `make deploy`. docs/deployment.md has the
# one-time setup it relies on.
#
# Only committed work on main is deployed, so the Pi's log can name the commit
# that is running. ALLOW_BRANCH=1 lets a committed feature branch through, for
# checking a milestone on the phones before it merges.
set -euo pipefail

cd "$(dirname "$0")/.."

conf=deploy/deploy.conf
if [ ! -f "$conf" ]; then
	echo "$conf not found: copy it from $conf.example and fill it in" >&2
	exit 1
fi
# shellcheck source=deploy.conf.example
source "$conf"

pi="$PI_USER@$PI_HOST"
url="http://$PI_HOST:$PORT/"
binary=build/roundtrip-linux-arm64

step=""
start() {
	step=$1
	echo
	echo "==> $step"
}
trap 'echo; echo "DEPLOY FAILED while $step" >&2' ERR

start "checking the work is committed"
if [ -n "$(git status --porcelain)" ]; then
	echo "There are uncommitted changes or new files; commit or remove them first:" >&2
	git status --short >&2
	false
fi
branch=$(git rev-parse --abbrev-ref HEAD)
if [ "$branch" != main ]; then
	if [ "${ALLOW_BRANCH:-}" != 1 ]; then
		echo "This is $branch, not main. Merge it first, or run ALLOW_BRANCH=1 make deploy to check it on the phones." >&2
		false
	fi
	echo "WARNING: deploying $branch, not main"
fi
commit=$(git rev-parse --short=7 HEAD)
echo "Deploying $commit ($branch)"

start "running the tests"
make test

start "checking the Pi is 64-bit ARM"
arch=$(ssh "$pi" uname -m)
if [ "$arch" != aarch64 ]; then
	echo "The Pi reports $arch, but the build is for aarch64" >&2
	false
fi

start "building for the Pi"
make build-pi

# Go records in the binary whether the tree had changes. This also catches
# make generate rewriting committed files, which the first check cannot see.
start "checking the build matches the commit"
if ! go version -m "$binary" | grep -q 'vcs.modified=false'; then
	echo "The build includes changes that are not committed:" >&2
	git status --short >&2
	false
fi

start "copying to the Pi"
scp -q "$binary" "$pi:roundtrip-new"

start "snapshotting, installing and restarting on the Pi"
ssh "$pi" sudo -n /usr/local/sbin/roundtrip-pi install

# systemd restarts a crashing app, so one look could catch it in between.
# Wait a moment, then give it a few tries.
start "checking Roundtrip answers at $url"
sleep 2
for _ in 1 2 3 4 5 6 7 8 9 10; do
	if curl -fsS -o /dev/null --max-time 2 "$url"; then
		echo
		echo "Deployed $commit: Roundtrip answers at $url"
		exit 0
	fi
	sleep 1
done

trap - ERR
cat >&2 <<EOF

DEPLOY FAILED: Roundtrip did not answer at $url

See why, on the Pi:
  sudo journalctl -u roundtrip -n 50

Put the previous version back, on the Pi:
  sudo systemctl stop roundtrip
  sudo cp -p /opt/roundtrip/roundtrip.previous /opt/roundtrip/roundtrip

If this version added a database migration, restore the database now, before
starting: the previous version may start on the newer database and then
misbehave. Use the deploy snapshot from just before the first failed deploy,
chosen by the time in its name: "Restore a snapshot" in docs/deployment.md.
It ends by starting Roundtrip. Otherwise start it:
  sudo systemctl reset-failed roundtrip
  sudo systemctl start roundtrip
EOF
exit 1
