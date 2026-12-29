#!/bin/sh
# Entrypoint of the release image (ADR-0039): run the server as the owner of
# the mounted data directory, so what it writes on the host belongs to the
# person who installed it and not to root. An explicit `user:` in compose is
# left alone, and an install whose files are already root-owned keeps running
# as root, with one line saying how to change that.
#
# `restore-records` or `migrate-records` as the first argument runs that
# offline command instead of the server, as the same user.
set -eu

program=/usr/local/bin/sumisura
case ${1:-} in
restore-records | migrate-records)
	program=/usr/local/bin/$1
	shift
	;;
esac
data=${DATA_DIR:-/workspace/data}
output=${PROJECT_ROOT:-/workspace}/output

if [ "$(id -u)" != 0 ]; then
	[ -w "${HOME:-/}" ] || export HOME=/tmp
	exec "$program" "$@"
fi

# No data directory mounted: there is no owner to follow.
[ -d "$data" ] || exec "$program" "$@"

uid=$(stat -L -c %u "$data")
gid=$(stat -L -c %g "$data")

as_root() {
	echo "sumisura: running as root because $1; to run as your own user, run on the host: sudo chown -R \"\$(id -u):\$(id -g)\" data output, then restart (with rootless Docker root is expected)" >&2
	shift
	exec "$program" "$@"
}

[ "$uid" != 0 ] || as_root "$data is owned by root" "$@"

# Docker creates a missing bind-mount source as root, and without the mount
# only root can create it under /workspace. An empty directory holds nothing
# of the user's, so hand it to the data owner.
if [ ! -e "$output" ]; then
	mkdir -p "$output"
	chown "$uid:$gid" "$output"
elif [ "$(stat -L -c %u "$output")" = 0 ] && [ -z "$(ls -A "$output")" ]; then
	chown "$uid:$gid" "$output"
fi

[ -z "$(find "$data/" "$output/" -user 0 -print | head -n 1)" ] ||
	as_root "some files under data/ or output/ are owned by root" "$@"

for dir in "$data" "$output"; do
	setpriv --reuid="$uid" --regid="$gid" --clear-groups test -w "$dir" ||
		as_root "the owner of $data (uid $uid) cannot write to $dir" "$@"
done

export HOME=/tmp
exec setpriv --reuid="$uid" --regid="$gid" --clear-groups --no-new-privs "$program" "$@"
