# Shell integration for bash and zsh (issue #13). Pegasus sends this to a shell
# that waits for it with the echo out of sight, and the shell evaluates it.
# Nothing here is written to a file. Lines that start with # are not sent.
#
# The shell prints OSC 133 markers with an id:
#   A  a new prompt, so the shell is free       id: the key of the session
#   R  the shell waits for a command            id: the key of the session
#   F  the shell does not take the integration  id: the key of the session
#   L  how many line ends the prompt has        id: the key of the session
#   P  the process ID of the shell              id: the key of the session
#   I  1 if the shell is free, when asked       id: the key of the session
#   C  the output of the command starts here    id: the one of the command
#   D  the command ended, with its exit code    id: the one of the command
#
# Every expansion is quoted, because the user or a command may set IFS to
# anything. A word of one letter is quoted too: it may be a global alias of zsh.
# Pegasus replaces @KEY@ and @SUDO@.
__pegasus_key=@KEY@; __pegasus_command=; __pegasus_id=
__pegasus_mark() { builtin printf '\033]133;%s;aid=%s\007' "$1" "$2"; }

# A read-only variable would stop the script halfway. The try is in a subshell.
if ! (PROMPT_COMMAND=; SUDO_PROMPT=; precmd_functions=(); zshaddhistory_functions=()) 2>/dev/null; then
__pegasus_mark 'F' "$__pegasus_key"
else
export SUDO_PROMPT='@SUDO@'

# Reads an id, a length and a command, which comes encoded so that no key of the
# line editor or of the terminal can change it, and marks the start of its
# output. A command that did not arrive whole is not run. A line goes to REPLY,
# where IFS takes nothing from its end, since IFS may be read-only.
__pegasus_receive() {
local code=$? REPLY= text= length=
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
__pegasus_prompt() {
local code=$?
if [ -n "${ZSH_VERSION-}" ]; then builtin unsetopt localoptions; fi
__pegasus_end "$code"
__pegasus_at=1
__pegasus_mark 'A' "$__pegasus_key"
return "$code"
}

# The line that runs a command. Two control characters type it, whatever is in
# the line editor by then. The eval is outside of any function, so the command
# declares variables as it would at the prompt.
#
# The line is one compound command without quotes, so that a shell which gets
# only the end of it refuses it whole. __pegasus_receive leaves IFS empty, which
# keeps __pegasus_go in one piece, and nothing in that is a glob.
__pegasus_go='{ __pegasus_plain; __pegasus_restore; } 2>/dev/null; builtin eval "$__pegasus_command"'
__pegasus_line=' { { __pegasus_receive; } 2>/dev/null; builtin eval $__pegasus_go; { __pegasus_end; } 2>/dev/null; }'

# __pegasus_private keeps the IDs out of the environment of the programs the
# shell starts, also under "set -a", because whoever has one can forge a marker.
if [ -n "${ZSH_VERSION-}" ]; then
__pegasus_private() { typeset -g +x __pegasus_key __pegasus_id __pegasus_command __pegasus_line __pegasus_go __pegasus_code __pegasus_ifs __pegasus_held __pegasus_aliases __pegasus_at; }
__pegasus_expands() { [[ -o aliases ]]; }
__pegasus_alias_save() { :; }
__pegasus_alias_off() { builtin unsetopt aliases; }
__pegasus_alias_on() { builtin setopt aliases; }
typeset -ga precmd_functions zshaddhistory_functions
__pegasus_remember() { builtin print -sr -- "$__pegasus_command"; }
__pegasus_hook() {
[[ "${precmd_functions[*]}" == __pegasus_prompt* ]] || precmd_functions=(__pegasus_prompt "${(@)precmd_functions:#__pegasus_prompt}")
}
__pegasus_kept() { [[ "$1" != *'{ __pegasus_receive; }'* ]]; }
zshaddhistory_functions+=(__pegasus_kept)
__pegasus_type() { BUFFER=$__pegasus_line; zle .accept-line; }
zle -N __pegasus_type
# Pegasus asks with SIGURG whether the shell is free. The answer comes from the
# line editor alone, at the first line of a command and with no key waiting. It
# is a function, because a string given to trap that calls zle crashes zsh 5.9.
__pegasus_look() {
if [[ "$CONTEXT" == start && "$PENDING" == 0 && "$KEYS_QUEUED_COUNT" == 0 ]]; then __pegasus_mark 'I;1' "$__pegasus_key"; else __pegasus_mark 'I;0' "$__pegasus_key"; fi
}
zle -N __pegasus_look
if [ -z "${functions[TRAPURG]-}" ]; then
TRAPURG() { if zle; then zle __pegasus_look; fi; }
__pegasus_mark "P;$$" "$__pegasus_key"
fi
for __pegasus_map in emacs viins vicmd; do bindkey -M "$__pegasus_map" '^X^_' __pegasus_type; done
__pegasus_part=$(builtin print -rP -- "${PROMPT-}")
else
# history -s replaces the line that called it, when that one was saved.
__pegasus_remember() { builtin history -s -- "$__pegasus_command"; }
__pegasus_private() { export -n __pegasus_leave __pegasus_size __pegasus_asks __pegasus_key __pegasus_id __pegasus_command __pegasus_line __pegasus_go __pegasus_run __pegasus_code __pegasus_ifs __pegasus_held __pegasus_aliases __pegasus_at; }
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
# A user who exports PROMPT_COMMAND hands it to shells without these functions.
# There __pegasus_run is unset, and the hook only keeps the last exit code.
__pegasus_run=__pegasus_prompt
__pegasus_call='builtin eval "${__pegasus_run-(exit $?)}"'
__pegasus_hook() {
case "${PROMPT_COMMAND-}" in
"$__pegasus_call"*) ;;
*) PROMPT_COMMAND=$__pegasus_call${PROMPT_COMMAND:+$'\n'$PROMPT_COMMAND} ;;
esac
if [ -n "${__pegasus_asks-}" ]; then
case "${PS0-}" in "$__pegasus_leave"*) ;; *) PS0=$__pegasus_leave${PS0-} ;; esac
case "${PS2-}" in "$__pegasus_leave"*) ;; *) PS2=$__pegasus_leave${PS2-} ;; esac
fi
}
# Pegasus asks with SIGWINCH whether the shell is free: it is the signal nobody
# minds that bash handles while it waits for a key. __pegasus_at is 1 from the
# prompt until the first line is entered. PS0 and PS2 set it back, and show
# nothing. A new size of the window causes the signal too, and is no question.
__pegasus_leave='${__pegasus_key:$((__pegasus_at=0)):0}'
__pegasus_look() {
local code=$? size="${LINES-} ${COLUMNS-}"
if [ "$size" != "$__pegasus_size" ]; then
__pegasus_size=$size
__pegasus_mark 'I;2' "$__pegasus_key"
elif [ "$__pegasus_at" = 1 ] && ! builtin read -t 0; then
__pegasus_mark 'I;1' "$__pegasus_key"
else
__pegasus_mark 'I;0' "$__pegasus_key"
fi
return "$code"
}
if [ -z "$(builtin trap -p WINCH)" ] && builtin shopt -q promptvars && [[ "${PS2@a}" != *x* ]] && (PS0=; PS2=) 2>/dev/null; then
__pegasus_size="${LINES-} ${COLUMNS-}"
__pegasus_asks=1
builtin trap __pegasus_look WINCH
__pegasus_mark "P;$$" "$__pegasus_key"
fi
bind -m emacs '"\C-x\C-]": kill-whole-line' 2>/dev/null
bind -m vi-insert '"\C-x\C-]": kill-whole-line' 2>/dev/null
bind -m vi-command '"\C-x\C-]": kill-whole-line' 2>/dev/null
bind -m emacs "\"\C-x\C-_\": \"\C-x\C-]$__pegasus_line\C-m\"" 2>/dev/null
bind -m vi-insert "\"\C-x\C-_\": \"\C-x\C-]$__pegasus_line\C-m\"" 2>/dev/null
bind -m vi-command "\"\C-x\C-_\": \"\C-x\C-]i$__pegasus_line\C-m\"" 2>/dev/null
__pegasus_part=${PS1-}
__pegasus_part=${__pegasus_part//\\n/$'\n'}
fi
__pegasus_part=${__pegasus_part//[!$'\n']/}
__pegasus_mark "L;${#__pegasus_part}" "$__pegasus_key"
__pegasus_hook
__pegasus_private
fi
unset __pegasus_map
