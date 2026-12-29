import type { BlockTexts } from '../blockLayers'
import type { BlockSurroundings } from '../drawCommandBlocks'

/** The texts of a block as a test looks for them. */
export const fakeBlockTexts: BlockTexts = {
  agent: 'Agent',
  copyOutput: 'Copy output',
  copySoFar: 'Copy so far',
  copied: 'Copied',
  copyFailed: 'Could not copy',
  exitCode: (code) => `Exit code ${code}`,
}

/** Records what was copied. Set `isClipboardBroken` to let copies fail. */
export class FakeBlockSurroundings implements BlockSurroundings {
  readonly texts = fakeBlockTexts
  readonly copied: string[] = []
  isClipboardBroken = false
  readonly onCopyOutput = async (output: string) => {
    if (this.isClipboardBroken) return false
    this.copied.push(output)
    return true
  }
}
