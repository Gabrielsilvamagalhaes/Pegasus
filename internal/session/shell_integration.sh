# Shell integration for bash and zsh (issue #13). Pegasus sends this to a shell
# that waits for it with the echo out of sight, and the shell evaluates it.
# Nothing here is written to a file. Lines that start with # are not sent.
#
# The shell prints OSC 133 markers with an id:
#   A  a new prompt, so the shell is free       id: the key of the session
#   R  the shell waits for a command            id: the key of the session
#   L  how many line ends the prompt has        id: the key of the session
#   C  the output of the command starts here    id: the one of the command
#   D  the command ended, with its exit code    id: the one of the command
#
# Pegasus replaces @KEY@ and @SUDO@.
__pegasus_key=@KEY@; __pegasus_command=; __pegasus_id=
export SUDO_PROMPT='@SUDO@'
__pegasus_mark() { builtin printf '\033]133;%s;aid=%s\007' "$1" "$2"; }

# Reads an id, a length and a command, which comes encoded so that no key of the
# line editor or of the terminal can change it, and marks the start of its
# output. A command that did not arrive whole is not run.
__pegasus_receive() {
local code=$? line= text= length=
__pegasus_id=
__pegasus_mark R "$__pegasus_key"
IFS= builtin read -r __pegasus_id
IFS= builtin read -r length
while IFS= builtin read -r line && [ "$line" != . ]; do text=$text$line; done
if [ "${#text}" != "$length" ]; then text= __pegasus_id=; fi
__pegasus_command=$(builtin printf '%b.' "$text")
__pegasus_command=${__pegasus_command%.}
if [ -n "$__pegasus_command" ]; then __pegasus_remember; fi
if [ -n "$__pegasus_id" ]; then __pegasus_mark C "$__pegasus_id"; fi
return $code
}

# Runs right after the command, and again before the prompt for one that
# Ctrl+C cut short. It puts the prompt hook back if the command removed it.
__pegasus_end() {
if [ -n "$__pegasus_id" ]; then __pegasus_mark "D;$1" "$__pegasus_id"; __pegasus_id=; fi
__pegasus_hook
return $1
}
__pegasus_prompt() {
local code=$?
__pegasus_end $code
__pegasus_mark A "$__pegasus_key"
return $code
}

# The line that runs a command. Two control characters type it, whatever is in
# the line editor by then. The eval is outside of any function, so the command
# declares variables as it would at the prompt.
__pegasus_line=' { __pegasus_receive; } 2>/dev/null; builtin eval "$__pegasus_command"; { __pegasus_end $?; } 2>/dev/null'

if [ -n "${ZSH_VERSION-}" ]; then
typeset -ga precmd_functions zshaddhistory_functions
__pegasus_remember() { builtin print -sr -- "$__pegasus_command"; }
__pegasus_hook() {
[[ "${precmd_functions[*]}" == __pegasus_prompt* ]] || precmd_functions=(__pegasus_prompt ${precmd_functions:#__pegasus_prompt})
}
__pegasus_kept() { [[ "$1" != *'{ __pegasus_receive; }'* ]]; }
zshaddhistory_functions+=(__pegasus_kept)
__pegasus_type() { BUFFER=$__pegasus_line; zle .accept-line; }
zle -N __pegasus_type
for __pegasus_map in emacs viins vicmd; do bindkey -M $__pegasus_map '^X^_' __pegasus_type; done
__pegasus_part=$(builtin print -rP -- "${PROMPT-}")
if [ "${__pegasus_space-}" = off ]; then unsetopt histignorespace; fi
unset __pegasus_space
else
# history -s replaces the line that called it, when that one was saved.
__pegasus_remember() { builtin history -s -- "$__pegasus_command"; }
__pegasus_hook() {
case ${PROMPT_COMMAND-} in
__pegasus_prompt*) ;;
*) PROMPT_COMMAND=__pegasus_prompt${PROMPT_COMMAND:+$'\n'$PROMPT_COMMAND} ;;
esac
}
__pegasus_macro=${__pegasus_line//\"/\\\"}
bind -m emacs '"\C-x\C-]": kill-whole-line' 2>/dev/null
bind -m vi-insert '"\C-x\C-]": kill-whole-line' 2>/dev/null
bind -m vi-command '"\C-x\C-]": kill-whole-line' 2>/dev/null
bind -m emacs "\"\C-x\C-_\": \"\C-x\C-]$__pegasus_macro\C-m\"" 2>/dev/null
bind -m vi-insert "\"\C-x\C-_\": \"\C-x\C-]$__pegasus_macro\C-m\"" 2>/dev/null
bind -m vi-command "\"\C-x\C-_\": \"\C-x\C-]i$__pegasus_macro\C-m\"" 2>/dev/null
__pegasus_macro=$(HISTTIMEFORMAT= builtin history 1)
case $__pegasus_macro in
*__pegasus_script*)
__pegasus_macro=${__pegasus_macro#"${__pegasus_macro%%[0-9]*}"}
builtin history -d "${__pegasus_macro%%[!0-9]*}"
;;
esac
unset __pegasus_macro
__pegasus_part=${PS1-}
__pegasus_part=${__pegasus_part//\\n/$'\n'}
fi
__pegasus_part=${__pegasus_part//[!$'\n']/}
__pegasus_mark "L;${#__pegasus_part}" "$__pegasus_key"
__pegasus_hook
unset __pegasus_map __pegasus_script __pegasus_part
