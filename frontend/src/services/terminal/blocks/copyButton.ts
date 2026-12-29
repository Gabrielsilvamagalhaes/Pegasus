/** What the button that copies the output of a block says. */
export interface CopyTexts {
  copyOutput: string
  copied: string
  copyFailed: string
}

/** What a click on the button does. */
export interface CopyActions {
  /** Resolves to whether the output got to the clipboard. */
  copy(): Promise<boolean>
  /** Shows on the output itself that it was copied, until the returned function runs. */
  light(): () => void
}

/** Milliseconds for which the button tells how the copy went. */
export const copyResultTime = 1600

const iconPaths = {
  // Two sheets.
  copyOutput:
    '<rect x="5.5" y="5.5" width="8" height="8" rx="1.5"/><path d="M10.5 5.5v-2a1 1 0 0 0-1-1h-6a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h2"/>',
  copied: '<path d="m3 8.5 3 3 7-7"/>',
  copyFailed: '<path d="m4 4 8 8M12 4l-8 8"/>',
} satisfies Record<keyof CopyTexts, string>

const iconOf = (face: keyof CopyTexts) =>
  `<svg viewBox="0 0 16 16" width="12" height="12" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true">${iconPaths[face]}</svg>`

/**
 * Creates the button that copies the output of a block and then says for a moment how that
 * went.
 *
 * @example labels.append(createCopyButton(texts, { copy, light }))
 */
export function createCopyButton(texts: CopyTexts, actions: CopyActions): HTMLButtonElement {
  const button = document.createElement('button')
  const show = (face: keyof CopyTexts) => {
    button.className = face === 'copyOutput' ? 'block-copy' : `block-copy ${face}`
    button.innerHTML = iconOf(face)
    button.append(texts[face])
  }
  let endResult = () => {}
  const onCopyClick = async () => {
    const isCopied = await actions.copy()
    endResult()
    show(isCopied ? 'copied' : 'copyFailed')
    const putOut = isCopied ? actions.light() : () => {}
    const timer = setTimeout(() => endResult(), copyResultTime)
    endResult = () => {
      clearTimeout(timer)
      putOut()
      show('copyOutput')
    }
  }
  button.type = 'button'
  button.name = 'copy-output'
  button.tabIndex = -1
  button.setAttribute('aria-live', 'polite')
  show('copyOutput')
  button.addEventListener('click', onCopyClick)
  // The terminal keeps the focus.
  button.addEventListener('mousedown', (event) => event.preventDefault())
  return button
}
