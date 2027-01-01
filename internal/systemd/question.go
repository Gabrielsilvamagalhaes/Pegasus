package systemd

// shellSetup finds systemctl where a login shell would, and keeps the answers in English
// and in UTC, whatever the server speaks.
const shellSetup = `PATH=$PATH:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin; export LC_ALL=C TZ=UTC SYSTEMD_COLORS=0; `

// shownProperties are the ones serviceOf reads.
const shownProperties = "Id,Description,LoadState,ActiveState,SubState,Type,Result,UnitFileState,FragmentPath," +
	"MainPID,MemoryCurrent,NRestarts,CanReload,ExecMainStatus,StateChangeTimestamp"

// overviewQuestion asks for everything in one go. It has no single quote, because it is in
// some for the login shell. Each unit goes by name, because systemctl forgets a service
// that never started unless it is asked for. Only the first 20 that failed bring the end
// of their log, which is enough for a panel and keeps the answer short.
const overviewQuestion = `sh -c '` + shellSetup + `set -f
part() { printf "\n` + partMark + `%s\n" "$1"; }
if ! [ -d /run/systemd/system ] || ! command -v systemctl >/dev/null; then part absent; exit; fi
part version; systemctl --version | head -n 1
part now; date +%s
part root; if [ "$(id -u)" = 0 ] || command -v sudo >/dev/null; then echo yes; fi
names=$({ systemctl list-unit-files --type=service --no-legend --no-pager
	systemctl list-units --type=service --all --plain --no-legend --no-pager; } 2>/dev/null |
	while read -r unit rest; do case $unit in *@.service) ;; *.service) printf "%s\n" "$unit" ;; esac; done | sort -u)
if [ -z "$names" ]; then part refused; systemctl list-units --no-pager 2>&1 | head -n 3; exit; fi
units=$(systemctl show --no-pager --property=` + shownProperties + ` $names)
part units; printf "%s\n" "$units"
part processes; printf "%s\n" "$units" | while IFS="=" read -r property id; do
	[ "$property" = MainPID ] && [ "$id" != 0 ] && read -r name 2>/dev/null </proc/$id/comm && printf "%s %s\n" "$id" "$name"; done
systemctl list-units --type=service --state=failed,auto-restart --all --plain --no-legend --no-pager | head -n 20 |
	while read -r unit rest; do
		said=$(journalctl --quiet --no-pager --output=cat --lines=3 "_SYSTEMD_UNIT=$unit" 2>/dev/null)
		[ -n "$said" ] || said=$(journalctl --quiet --no-pager --output=cat --lines=3 --unit="$unit" 2>/dev/null)
		[ -n "$said" ] || continue
		part "log $unit"; printf "%s\n" "$said" | cut -c 1-400 | sed "s/^/ /"; done
part end
'`
