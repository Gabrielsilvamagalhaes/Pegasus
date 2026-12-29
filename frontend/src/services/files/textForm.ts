/** What an editor does not show of a text, and must not change. */
export interface TextForm {
  /** The byte order mark at the start. */
  hasMark: boolean
  /** Every line ends with \r\n. In a mixed text the \r stay where they are. */
  isWindows: boolean
}

const mark = '\uFEFF'

/**
 * Takes a text apart into its form and what is edited, where lines end with \n.
 *
 * @example const { body, form } = readTextForm(opened.text)
 */
export function readTextForm(text: string): { body: string; form: TextForm } {
  const hasMark = text.startsWith(mark)
  const isWindows = text.includes('\n') && !/(?<!\r)\n/.test(text)
  const rest = hasMark ? text.slice(mark.length) : text
  return {
    body: isWindows ? rest.replaceAll('\r\n', '\n') : rest,
    form: { hasMark, isWindows },
  }
}

/**
 * Puts together what `readTextForm` took apart.
 *
 * @example service.saveFile(id, path, writeTextForm(body, form), version)
 */
export function writeTextForm(body: string, form: TextForm): string {
  const text = form.isWindows ? body.replaceAll('\n', '\r\n') : body
  return form.hasMark ? mark + text : text
}
