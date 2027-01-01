# Shell integration for bash and zsh (issue #13). Pegasus sends this to a shell
# that waits for it with the echo out of sight, and the shell evaluates it.
# Nothing here is written to a file. Lines that start with # are not sent.
#
# The shell prints OSC 133 markers with an id:
#   A  a new prompt; 1 is a clean one, 0 has    id: the key of the session
#      input waiting, 2 cannot tell. exit= is
#      the exit code of the line before it, and
#      dir= the current directory, encoded
#   S  a line of the user starts, and never     id: the key of the session
#      the one that takes a command
#   R  the shell waits for a command            id: the key of the session
#   F  the shell does not take the integration  id: the key of the session
#   L  how many line ends the prompt has        id: the key of the session
#   C  the output of the command starts here    id: the one of the command
#   D  the command ended, with its exit code    id: the one of the command
#
# Every expansion is quoted, because the user or a command may set IFS to
# anything. A word of one letter is quoted too: it may be a global alias of zsh.
# Pegasus replaces @KEY@, @SUDO@ and @DIRECTORY@.
__pegasus_key=@KEY@; __pegasus_command=; __pegasus_id=
# The markers go to the terminal itself: the user may have sent the output of the
# shell, or of a line, to a file.
__pegasus_mark() { { builtin printf '\033]133;%s;aid=%s\007' "$1" "$2" > /dev/tty; } 2>/dev/null; }

# A read-only variable would stop the script halfway. The try is in a subshell.
if ! (PROMPT_COMMAND=; PS0=; SUDO_PROMPT=; precmd_functions=(); preexec_functions=(); zshaddhistory_functions=()) 2>/dev/null; then
__pegasus_mark 'F' "$__pegasus_key"
else
export SUDO_PROMPT='@SUDO@'

# Reads an id, a length and a command, which comes encoded so that no key of the
# line editor or of the terminal can change it, and marks the start of its
# output. A command that did not arrive whole is not run. A line goes to REPLY,
# where IFS takes nothing from its end, since IFS may be read-only.
__pegasus_receive() {
local code=$? REPLY= text= length=
unset __pegasus_ours
__pegasus_id=
__pegasus_mark 'R' "$__pegasus_key"
builtin read -r; __pegasus_id=$REPLY
builtin read -r; length=$REPLY
while builtin read -r && [ "$REPLY" != . ]; do text=$text$REPLY; done
if [ "${#text}" != "$length" ]; then text= __pegasus_id=; fi
__pegasus_code=$code
__pegasus_hold
if [ -z "$__pegasus_id" ]; then text=; fi
__pegasus_command=$(builtin printf '%b.' "$text")
__pegasus_command=${__pegasus_command%.}
if [ -n "$__pegasus_command" ]; then __pegasus_remember; fi
__pegasus_private
if [ -n "$__pegasus_id" ]; then __pegasus_mark 'C' "$__pegasus_id"; fi
}

# Empties IFS until __pegasus_restore. A read-only one stays, and may cut
# __pegasus_go in pieces that eval does not join to the same again. Then nothing
# runs, now or later.
__pegasus_hold() {
local piece= joined=
if (IFS=) 2>/dev/null; then
__pegasus_ifs=${IFS-unset}
__pegasus_held=1
IFS=
return
fi
for piece in $__pegasus_go; do joined="${joined:+$joined }$piece"; done
if [ -z "$joined" ] || [ "$joined" != "$__pegasus_go" ]; then __pegasus_id= __pegasus_go=; fi
}

# Gives IFS and the last exit code back to the command. __pegasus_held goes last:
# Ctrl+C may come before that, and __pegasus_end then does all of it again.
__pegasus_restore() {
if [ -n "${__pegasus_held-}" ]; then
if [ "$__pegasus_ifs" = unset ]; then unset IFS; else IFS=$__pegasus_ifs; fi
unset __pegasus_held
fi
return "$__pegasus_code"
}

# The command runs with the aliases of the user off, so that what runs is what
# the user approved and the policy judged (issue #19, f53). A global alias of zsh
# can turn a word of "ls X file" into "| xargs". An alias acts when a line is
# parsed, so this comes before the eval of the command. __pegasus_aliases says
# that they were on, and goes only once they are again, as __pegasus_held does.
__pegasus_plain() {
if [ -n "${ZSH_VERSION-}" ]; then builtin unsetopt localoptions; fi
if __pegasus_expands; then
__pegasus_alias_save
__pegasus_aliases=1
__pegasus_private
__pegasus_alias_off
fi
}

# Runs right after the command, and again before the prompt for one that
# Ctrl+C cut short. It puts the prompt hook back if the command removed it.
# zsh with localoptions would undo what a function sets when that returns.
__pegasus_end() {
local code="${1-$?}"
if [ -n "${ZSH_VERSION-}" ]; then builtin unsetopt localoptions; fi
if [ -n "${__pegasus_held-}" ]; then __pegasus_restore; fi
if [ -n "${__pegasus_aliases-}" ]; then __pegasus_alias_on; unset __pegasus_aliases; fi
if [ -n "$__pegasus_id" ]; then __pegasus_mark "D;$code" "$__pegasus_id"; __pegasus_id=; fi
__pegasus_hook
return "$code"
}

# Puts the current directory in __pegasus_dir. Others choose its bytes, so each one
# that is not plain goes as %XX: nothing in a name can end the marker or be taken
# for another option of it. No process is started, and a name of more than 1024
# bytes is left out. __pegasus_locate has the shell take bytes for characters.
__pegasus_encode() {
local __pegasus_path="${PWD-}" __pegasus_at=0 __pegasus_char=
if [ "${#__pegasus_path}" -gt 1024 ]; then return; fi
while [ "$__pegasus_at" -lt "${#__pegasus_path}" ]; do
__pegasus_char="${__pegasus_path:$__pegasus_at:1}"
case "$__pegasus_char" in
[!abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789/._-]) __pegasus_byte ;;
esac
__pegasus_dir="$__pegasus_dir$__pegasus_char"
__pegasus_at=$((__pegasus_at + 1))
done
}
# Also says whether the user can hand the terminal back here. A line that waits is
# run next. Without the hook that marks the start of a line, one that is still on
# its way would go unseen, so the prompt after a change of the hooks is not clean.
# Neither is one of a bash whose standard error, where PS0 goes, is no terminal.
__pegasus_prompt() {
local code=$? state=1 __pegasus_dir=
if [ -n "${ZSH_VERSION-}" ]; then builtin unsetopt localoptions; fi
__pegasus_end "$code"
unset __pegasus_ours
if __pegasus_has_input; then state=0; fi
if [ -n "${BASH_VERSION-}" ] && ! [ -t 2 ]; then __pegasus_unsure=1; fi
if [ -n "${__pegasus_unsure-}" ]; then state=2; unset __pegasus_unsure; fi
{ __pegasus_locate; } 2>/dev/null
__pegasus_mark "A;$state;exit=$code;dir=$__pegasus_dir" "$__pegasus_key"
return "$code"
}

# The line that runs a command. Two control characters type it, whatever is in
# the line editor by then. The eval is outside of any function, so the command
# declares variables as it would at the prompt.
#
# The line is one compound command without quotes, so that a shell which gets
# only the end of it refuses it whole. __pegasus_receive leaves IFS empty, which
# keeps __pegasus_go in one piece, and nothing in that is a glob.
#
# The same keys set __pegasus_ours first, so that this line prints no S. Pegasus
# takes every S for a line of the user that was still on its way (issue #20).
__pegasus_go='{ __pegasus_plain; __pegasus_restore; } 2>/dev/null; builtin eval "$__pegasus_command"'
__pegasus_line=' { { __pegasus_receive; } 2>/dev/null; builtin eval $__pegasus_go; { __pegasus_end; } 2>/dev/null; }'

# __pegasus_private keeps the IDs out of the environment of the programs the
# shell starts, also under "set -a", because whoever has one can forge a marker.
if [ -n "${ZSH_VERSION-}" ]; then
__pegasus_private() { typeset -g +x __pegasus_key __pegasus_id __pegasus_command __pegasus_line __pegasus_go __pegasus_code __pegasus_ifs __pegasus_held __pegasus_aliases __pegasus_unsure __pegasus_ours; }
__pegasus_expands() { [[ -o aliases ]]; }
__pegasus_alias_save() { :; }
__pegasus_alias_off() { builtin unsetopt aliases; }
__pegasus_alias_on() { builtin setopt aliases; }
__pegasus_locate() { builtin emulate -L zsh; builtin unsetopt multibyte; __pegasus_encode; }
__pegasus_byte() { __pegasus_char=$(( [##16] #__pegasus_char )); __pegasus_char="%${(l:2::0:)__pegasus_char}"; }
typeset -ga precmd_functions preexec_functions zshaddhistory_functions
# zselect looks for input without taking it. A zsh that lacks it cannot tell.
builtin zmodload zsh/zselect 2>/dev/null
__pegasus_started() { [[ -n "${__pegasus_ours-}" ]] || __pegasus_mark 'S' "$__pegasus_key"; }
__pegasus_has_input() { local -a waiting; { builtin zselect -t 0 -a waiting -r 0; } 2>/dev/null; }
__pegasus_is_hooked() { [[ "${preexec_functions[*]-}" == *__pegasus_started* && -n "${builtins[zselect]-}" ]]; }
__pegasus_remember() { builtin print -sr -- "$__pegasus_command"; }
__pegasus_hook() {
__pegasus_is_hooked || __pegasus_unsure=1
[[ "${precmd_functions[*]}" == __pegasus_prompt* ]] || precmd_functions=(__pegasus_prompt "${(@)precmd_functions:#__pegasus_prompt}")
[[ "${preexec_functions[*]-}" == *__pegasus_started* ]] || preexec_functions+=(__pegasus_started)
}
__pegasus_kept() { [[ "$1" != *'{ __pegasus_receive; }'* ]]; }
zshaddhistory_functions+=(__pegasus_kept)
__pegasus_type() { __pegasus_ours=1; BUFFER=$__pegasus_line; zle .accept-line; }
zle -N __pegasus_type
for __pegasus_map in emacs viins vicmd; do bindkey -M "$__pegasus_map" '^X^_' __pegasus_type; done
__pegasus_part=$(builtin print -rP -- "${PROMPT-}")
else
# history -s replaces the line that called it, when that one was saved.
__pegasus_remember() { builtin history -s -- "$__pegasus_command"; }
__pegasus_private() { export -n __pegasus_start __pegasus_hooked __pegasus_key __pegasus_id __pegasus_command __pegasus_line __pegasus_go __pegasus_run __pegasus_code __pegasus_ifs __pegasus_held __pegasus_aliases __pegasus_unsure __pegasus_ours; }
# Turning expand_aliases on again inside PROMPT_COMMAND has no effect: bash puts
# the parser back as it was. After Ctrl+C there is no other place, so the aliases
# themselves are put aside. Names and values come in the same order.
__pegasus_expands() { [ "${#BASH_ALIASES[@]}" -gt 0 ]; }
__pegasus_alias_off() { builtin unalias -a; }
__pegasus_alias_save() {
__pegasus_alias_names=("${!BASH_ALIASES[@]}")
__pegasus_alias_values=("${BASH_ALIASES[@]}")
}
__pegasus_alias_on() {
local at=
for at in "${!__pegasus_alias_names[@]}"; do
builtin alias -- "${__pegasus_alias_names[$at]}=${__pegasus_alias_values[$at]}"
done
}
# bash gives the locale back when the function returns. A user can make LC_ALL
# read-only, and then the directory stays unknown.
__pegasus_locate() {
local LC_ALL=C
if [ "$LC_ALL" = C ]; then __pegasus_encode; fi
}
__pegasus_byte() { builtin printf -v __pegasus_char '%%%02X' "'$__pegasus_char"; }
# A user who exports PROMPT_COMMAND hands it to shells without these functions.
# There __pegasus_run is unset, and the hook only keeps the last exit code.
__pegasus_run=__pegasus_prompt
# bash shows PS0 when it has read a line and before it runs it. The marker is text
# in it and no command, because a subshell would set off the CHLD trap of the user
# at every line (issue #20, f65). A shell that inherits PS0 has no key and shows
# nothing. bash writes PS0 where it writes its prompt, to the standard error.
__pegasus_start='${__pegasus_ours-${__pegasus_key:+\033]133;S;aid=$__pegasus_key\a}}'
__pegasus_has_input() { builtin read -t 0; }
__pegasus_is_hooked() {
builtin shopt -q promptvars || return
case "${PS0-}" in "$__pegasus_start"*) [ "${PROMPT_COMMAND[*]-}" = "$__pegasus_hooked" ] ;; *) return 1 ;; esac
}
__pegasus_call='builtin eval "${__pegasus_run-(exit $?)}"'
__pegasus_hook() {
__pegasus_is_hooked || __pegasus_unsure=1
case "${PROMPT_COMMAND-}" in
"$__pegasus_call"*) ;;
*) PROMPT_COMMAND=$__pegasus_call${PROMPT_COMMAND:+$'\n'$PROMPT_COMMAND} ;;
esac
if builtin shopt -q promptvars; then
case "${PS0-}" in "$__pegasus_start"*) ;; *) PS0=$__pegasus_start${PS0-} ;; esac
elif [ -n "${PS0-}" ]; then
PS0=${PS0#"$__pegasus_start"}
fi
__pegasus_hooked="${PROMPT_COMMAND[*]-}"
}
bind -m emacs '"\C-x\C-]": kill-whole-line' 2>/dev/null
bind -m emacs -x '"\C-x\C-^": __pegasus_ours=' 2>/dev/null
bind -m vi-insert '"\C-x\C-]": kill-whole-line' 2>/dev/null
bind -m vi-insert -x '"\C-x\C-^": __pegasus_ours=' 2>/dev/null
bind -m vi-command '"\C-x\C-]": kill-whole-line' 2>/dev/null
bind -m vi-command -x '"\C-x\C-^": __pegasus_ours=' 2>/dev/null
bind -m emacs "\"\C-x\C-_\": \"\C-x\C-]\C-x\C-^$__pegasus_line\C-m\"" 2>/dev/null
bind -m vi-insert "\"\C-x\C-_\": \"\C-x\C-]\C-x\C-^$__pegasus_line\C-m\"" 2>/dev/null
bind -m vi-command "\"\C-x\C-_\": \"\C-x\C-]\C-x\C-^i$__pegasus_line\C-m\"" 2>/dev/null
__pegasus_part=${PS1-}
__pegasus_part=${__pegasus_part//\\n/$'\n'}
fi
__pegasus_part=${__pegasus_part//[!$'\n']/}
__pegasus_mark "L;${#__pegasus_part}" "$__pegasus_key"
# A tab of the last time goes back to where it was, before the first prompt that the
# user sees. It comes encoded as a command does. One that is gone changes nothing.
__pegasus_part=$(builtin printf '%b.' '@DIRECTORY@')
__pegasus_part=${__pegasus_part%.}
if [ -n "$__pegasus_part" ]; then builtin cd -- "$__pegasus_part" >/dev/null 2>&1; fi
__pegasus_hook
__pegasus_private
fi
unset __pegasus_map
