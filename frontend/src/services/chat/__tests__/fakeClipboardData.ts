/** What a paste brings. A list of files that the browser hides has an empty text. */
export function clipboardData(files: File[], texts: Record<string, string> = {}): DataTransfer {
  const held = { files, types: Object.keys(texts), getData: (type: string) => texts[type] ?? '' }
  return held as unknown as DataTransfer
}

/** An image as a screenshot tool leaves it in the clipboard. */
export const screenshot = () => new File(['png'], 'image.png', { type: 'image/png' })
