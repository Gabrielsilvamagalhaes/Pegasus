#!/bin/sh
# Installs the public key of this test run for keyuser, makes the host key and
# runs sshd in the foreground. The container ends after LIFETIME_SECONDS, so
# that one whose test process was killed does not stay behind.
set -eu

: "${AUTHORIZED_KEY:?expected an authorized_keys line for keyuser}"
: "${LIFETIME_SECONDS:?expected the seconds the container may live}"

install -d -m 700 -o keyuser -g keyuser /home/keyuser/.ssh
printf '%s\n' "$AUTHORIZED_KEY" >/home/keyuser/.ssh/authorized_keys
chown keyuser:keyuser /home/keyuser/.ssh/authorized_keys
chmod 600 /home/keyuser/.ssh/authorized_keys

ssh-keygen -q -t ed25519 -N '' -f /etc/ssh/ssh_host_ed25519_key
mkdir -p /run/sshd
exec timeout --signal=KILL "$LIFETIME_SECONDS" /usr/sbin/sshd -D -e
