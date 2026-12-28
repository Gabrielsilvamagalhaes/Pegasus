import type { BlockTexts } from '../blockLayers'
import type { BlockSurroundings } from '../drawCommandBlocks'

/** The texts of a block as a test looks for them. */
export const fakeBlockTexts: BlockTexts = {
  agent: 'Agent',
  copyOutput: 'Copy output',
  exitCode: (code) => `Exit code ${code}`,
}

/** Records what was copied. */
export class FakeBlockSurroundings implements BlockSurroundings {
  readonly texts = fakeBlockTexts
  readonly copied: string[] = []
  readonly onCopyOutput = (output: string) => {
    this.copied.push(output)
  }
}
