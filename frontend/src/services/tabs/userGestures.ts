/** What a person does to the window: pointing, typing, filling a field in. */
const gestureEvents = ['pointerdown', 'click', 'keydown', 'input', 'paste'] as const

/** Marks a question that connecting itself asks: its answer goes on with the wait. */
const partOfConnecting = '[data-part-of-connecting]'

function isAnswerToConnecting({ target }: Event): boolean {
  return target instanceof Element && target.closest(partOfConnecting) !== null
}

/**
 * Watches `target` for anything the user does. The returned function stops
 * watching and says whether they did nothing since the call, but for the answer to
 * a question of the connection.
 *
 * @example const untouched = watchUserGestures(window); await connect(); if (untouched()) show()
 */
export function watchUserGestures(target: EventTarget): () => boolean {
  let touched = false
  const onGesture = (event: Event) => {
    touched ||= !isAnswerToConnecting(event)
  }
  // Capture: a component that stops the event still counts.
  for (const name of gestureEvents) target.addEventListener(name, onGesture, true)
  return () => {
    for (const name of gestureEvents) target.removeEventListener(name, onGesture, true)
    return !touched
  }
}
