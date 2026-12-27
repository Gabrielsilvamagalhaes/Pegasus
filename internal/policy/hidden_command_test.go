package policy_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

func expectHidden(t *testing.T, want bool, commands ...string) {
	t.Helper()
	for _, command := range commands {
		if got := policy.MayHideCommand(command); got != want {
			t.Errorf("MayHideCommand(%q) = %t, want %t", command, got, want)
		}
	}
}

func TestOrdinaryCommandsHideNothing(t *testing.T) {
	expectHidden(t, false,
		"ls $HOME", "tail -n 5 *.log", "cd /tmp && make", `for f in *.txt; do wc -l "$f"; done`,
		"ls", "", " ", "ls -la; id", "rm -rf x; ls > y", "make test 2>&1 | tail -20", "npm run build && npm test || echo failed", "sleep 5 &",
		"ls\ncat x\n", "/usr/bin/id", "./run.sh --env=prod", "cat ~/notes.txt", "mkdir -p {a,b}/c", "echo [ok]", "ls a?b [ab]*", "du -sh ./*",
		"git commit -m 'fix: the summary $x `y`'", `git commit -m "correção"`, "git show HEAD~1:a.go", "git stash pop stash@{0}", `echo "it is \$5"`, `grep "x$" f`,
		`echo "took ${t}s"`, "echo ${x:-none} ${x%.txt} ${#}", "echo $1 $? $$ $@", "echo $(date +%F)", `echo "$(git rev-parse HEAD)"`, "echo `date '+%F'`", "tar czf $(date +%F).tgz src",
		"diff <(sort a) <(sort b)", "A=1 make", "A=$(id -u) B=\"$x\" ./run.sh", "x=1", "x=$(ls); echo $x", "export PATH=$PATH:/opt/bin", "export A B=1",
		"if [ -f x ]; then cat x; else touch x; fi", "[[ -f $x ]] && ls", "while read -r line; do echo \"$line\"; done < f", "until false; do sleep 1; done", "! grep -q x f",
		"{ ls; id; } > x", "(cd /srv && ls)", "if (ls); then id; fi", "for x in a b; do echo $x; done | sort", "for x\ndo echo $x\ndone", "test -n \"$x\" && ls", "time make", "time ! make", "make &> log", "make &>> log",
		"nohup ./run.sh $HOME > x 2>&1 &", "timeout 5 curl -s $URL", "timeout -k 1 5 make", "nice -n 10 make $T", "env A=1 B=\"$x\" make $y", "env", "exec > log", "command -v git", "stdbuf -oL make | cat",
		"find . -name '*.go' -exec wc -l {} +", `find "$DIR" -type f -name "*.log" -mtime +$DAYS`, `find . -exec grep x $HOME {} \;`, "ls | xargs rm -f", "ls | xargs -n 1 -I{} cp {} $DIR", "find . -print0 | xargs -0 wc",
		"sh deploy.sh $x", "bash -eu ./a.sh", "sh -c 'ls | wc -l'", `bash -lc "make deploy"`, `sh -c 'echo "$1"' x y`, "eval 'ls -l'", "eval ls -l", "xargs sh -c 'ls \"$0\"'",
		"docker run --rm -v $PWD:/x img make", "ssh $HOST uptime", "strace -f ls", "awk '{print $1}' f", "python3 -c 'print(1)'", "ls \\\n -l", "cat a\\ b", "set -e; ls", "cut -d: -f1 f", "echo a#b",
	)
}

// Issue #18: each of these ran sudo without a question on an automatic host.
func TestANameTheShellBuildsIsHidden(t *testing.T) {
	expectHidden(t, true,
		"/usr/bin/s[[:lower:]]do id", "x=s;x+=udo;$x id", "x=xsudo;${x#x} id", "$(printf s%s udo) id", "a=s;b=udo;$a$b id",
		"$x", "${x} id", "$x$y id", "\"$x\" id", "`x` id", "ls; $x", "ls && $x", "ls || $x", "ls | $x", "ls & $x", "ls |& $x", "ls\n$x", "A=1 $x id", ">f $x id", "2>f $x id", "<f $x", "2>&1 $x",
		"~/bin/x", "s{u,}do id", "/usr/bin/s?do id", "/usr/bin/su* id", "=sudo", "'ls' x", `"ls"`, `l""s`, `\ls`, "l's'", "ｌｓ", "<(ls) x",
		"if $x; then ls; fi", "if ls; then $x; fi", "if ls; then id; else $x; fi", "while $x; do ls; done", "for f in a; do $f; done", "! $x", "{ $x; }", "($x)", "(ls; $x)", "(ls) $x",
		"echo $($x)", "echo \"$($x)\"", "echo \"a $(ls; $x) b\"", "echo `$x`", "echo \"`$x`\"", "cat <($x)", "tee >($x)", "A=$($x)", "A=$($x) ls", "ls > $($x)", "for f in $($x); do ls; done", "[ -n $($x) ]",
		"time $x", "nohup $x", "command $x", "builtin $x", "exec $x", "env $x", "env A=1 $x", "env A=$x id", "env -i $x", "env -u B $x", "env -u $x ls", "env -S 'ls'", "nice -n 5 $x", "nice -5 $x", "timeout 5 $x", "timeout $x ls", "timeout --signal=KILL 5 ls", "xargs $x", "nohup nice $x", "nohup 'ls'",
		"- $x", "time ! $x", "time { $x; }", "time A=1 $x", "jobs -x $x id", "xargs &>f env", "exec 3<f $x", "flock f -c '$x id'", "tmux new '$x'",
		"find . -exec $x {} +", "find . -ok $x", "find . -exec {} \\;", "'2'>f", "find $x $y", "find . $x", "strace $x", "flock x $y", "setarch x sh",
	)
}

func TestATextTheShellRunsHasToBeReadable(t *testing.T) {
	expectHidden(t, true,
		`eval "$x"`, "eval $x", "eval '$x id'", "eval ls '&&' '$x'", "eval 'eval \"$x\"'", "source x", ". ./x", "trap '$x' EXIT", "alias x=y", "fc -s", "r", "history -s x", "coproc ls", "zpty x ls; zmodload x", "bind -x x", "hash -p x y", "shopt -s x", "enable -f x y",
		"sh", "ls | sh", "printf 's%s id' udo | bash", "sh -s", "sh < x", "bash -c \"$x\"", "bash -c $x", "sh -c", "sh -c '$x id'", "sh -c -e '$x id'", "sh -c -- '$x id'", "sh -c +e '$x id'", "sh -c 'ls; $0' x", "bash -lc '$x'", "/bin/sh -c '$x'", "nohup sh -c '$x'", "sh $x", "sh $x '$y'", "bash --rcfile x", "bash -i", "sh .bash_history", "sh /dev/stdin", "sh -c \"sh -c '$x'\"",
		"xargs env", "xargs sh", "xargs nice", "xargs find .", "xargs -I{} {} id", "xargs -I X X id", "xargs -IX X id", "xargs -I{} sh -c 'ls {}'", "xargs -I{} sh -c '{} id'", "xargs --replace ls", "xargs -i ls", "parallel ls", "parallel ::: x", "echo x | parallel",
		"PROMPT_COMMAND=\"$x\"", "PS1='$(x)'", "export PROMPT_COMMAND=$x", "BASH_ENV=$x bash a.sh", "precmd_functions+=x", "x='$(id)'", "x='`id`'; test -v $x", "test -v 'a[$(x)]'", "read 'a[$(x)]'", "printf -v $x y", "printf -v a y", "export $x", "export ${x}AND=y", "declare $x=1", "read $x", "unset $x",
	)
}

// What this does not read is for the user, whatever it does.
func TestASyntaxThatIsNotReadIsHidden(t *testing.T) {
	expectHidden(t, true,
		"f() { ls; }", "f () { ls; }", "function f { ls; }", "case x in a) ls;; esac", "select x in a; do ls; done", "a=(1 2)", "((x=1))", "echo $((x))", "echo $[x]", "echo ${x@P}", "echo ${!x}", "echo ${x:=y}", "echo ${x:1}", "echo ${x[1]}", "echo $x[1]", "echo ${x}[1]", "echo ${(e)x}", "echo $~x", "echo $'x'", "echo $\"x\"",
		"cat <<E\nx\nE", "cat <<<x", "ls # x", "#", "ls 'x", "ls \"x", "ls `x", "ls $(x", "(ls", "ls)", "ls \\", "ls *(e:x:)", "for f (a b) ls", "for ((;;)); do ls; done", "{ ls }", "{ ls } always { $x }", "[[ x ]] ls", "[[ -f x && -f y ]]",
		"ls >! x $y", "ls >>(x)", "> (ls)", "ls >>| x", "ls &>! x", "ls\r", "ls \x1b", "ls \x00", "\u2003ls", "ls \u202e", "ls \xff", "'a''b'", "ls 'a''b'", "echo `echo \\`x\\``", "echo \"`echo \"x\"`\"", "done x", "fi $x", "let x=1", "repeat 3 ls", "NULLCMD=ls",
	)
}

func TestALongTextIsReadQuickly(t *testing.T) {
	for _, piece := range []string{"$(", "`", "${", "{", "s*", "\\", "'", "\"", "$x", "(", "eval ", "sh -c ", "nohup ", "xargs ", "find -exec ", "<(", "a ", ";"} {
		start := time.Now()
		policy.MayHideCommand(strings.Repeat(piece, 8*1024/len(piece)))
		if took := time.Since(start); took > time.Second {
			t.Errorf("a text of %q took %s", piece, took)
		}
	}
}

func TestAutomaticAsksAboutWhatMayBeHidden(t *testing.T) {
	automatic := policy.Policy{Level: policy.Automatic, Allowlist: []policy.Entry{"ls"}}
	for command, want := range map[string]bool{"rm x": true, "ls $HOME": true, "$x id": false} {
		if got := automatic.Allows(login, command); got != want {
			t.Errorf("Allows(%q) = %t, want %t", command, got, want)
		}
	}
	if !automatic.AsksForHidden(login, "$x id") || automatic.AsksForHidden(login, "rm x") {
		t.Error("only what may be hidden is asked about for that reason")
	}
	if automatic.AsksForHidden("root", "$x id") || shipped().AsksForHidden(login, "$x id") {
		t.Error("a host that asks about commands anyway gives this reason")
	}
}
