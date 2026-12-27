# Takes back what the loader changed in the shell. Pegasus sends this after the
# integration, or in place of it when the user took the terminal before the shell
# asked for it (issue #19). Lines that start with # are not sent.
if [ "${__pegasus_space-}" = off ]; then unsetopt histignorespace; fi
if [ -z "${ZSH_VERSION-}" ]; then
__pegasus_macro=$(HISTTIMEFORMAT= builtin history 1)
case "$__pegasus_macro" in
*__pegasus_script*)
__pegasus_macro=${__pegasus_macro#"${__pegasus_macro%%[0-9]*}"}
builtin history -d "${__pegasus_macro%%[!0-9]*}"
;;
esac
fi
unset __pegasus_space __pegasus_macro __pegasus_ifs __pegasus_script __pegasus_part __pegasus_rest
