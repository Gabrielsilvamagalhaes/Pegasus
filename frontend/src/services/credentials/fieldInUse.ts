const fields = 'input, textarea, select, [contenteditable]'

/**
 * Whether keys pressed now go to a field or a terminal, whose input is a
 * textarea. Nothing may take the focus by itself then. A field that was covered
 * no longer takes keys, so it does not count.
 *
 * @example if (!isFieldInUse()) terminal.focus()
 */
export function isFieldInUse(): boolean {
  const active = document.activeElement
  return !!active?.matches(fields) && !active.closest('[inert]')
}

/** A pause this long in the typing means that the next key is a new decision. */
const typingPauseMs = 1000

/**
 * Follows the keyboard of `target`. `isPaused` says whether nobody typed for a
 * while, wherever the keys went.
 *
 * @example const typing = watchTyping(window); if (typing.isPaused()) input.focus()
 */
export function watchTyping(target: EventTarget): { isPaused(): boolean; stop(): void } {
  let lastKeyAt = Number.NEGATIVE_INFINITY
  const onKey = () => {
    lastKeyAt = Date.now()
  }
  target.addEventListener('keydown', onKey, true)
  return {
    isPaused: () => Date.now() - lastKeyAt > typingPauseMs,
    stop: () => target.removeEventListener('keydown', onKey, true),
  }
}
