import { type CommandBlock, isFailedBlock } from './commandBlocks'
import { type CopyTexts, createCopyButton } from './copyButton'
import type { ShownBlock } from './shownBlocks'
import './commandBlocks.css'

/** What the interface says about a block, in the language of the user. */
export interface BlockTexts extends CopyTexts {
  agent: string
  /** Takes the place of `copyOutput` while the command runs. */
  copySoFar: string
  exitCode(code: number): string
}

/** A block to draw, with the row of its labels, counted from its first one on screen. */
export interface DrawnBlock extends ShownBlock {
  /** Tells where labels of this width go. */
  labelRow(labelsWidth: number): number
  /** Where the output starts, counted the same way. */
  outputRow: number
  isPointedAt: boolean
  /** Whether it printed something, which a command that runs may do later. */
  canCopy: boolean
}

/** The two layers around the text of a terminal. */
export interface BlockLayers {
  draw(blocks: readonly DrawnBlock[], cellHeight: number): void
  dispose(): void
}

interface BlockElements {
  ground: HTMLElement
  labels: HTMLElement
  copyButton: HTMLButtonElement | null
  /** Null until measured, and again once there is a button. The result of a copy does not count. */
  labelsWidth: number | null
}

interface BlockFace {
  texts: BlockTexts
  onCopyClick(block: CommandBlock): Promise<boolean>
}

function appendElement(parent: HTMLElement, className: string, text = ''): HTMLElement {
  const element = document.createElement('div')
  element.className = className
  element.textContent = text
  parent.append(element)
  return element
}

/** Lets a light run down the output in `ground`, and returns what puts it out. */
function lightOutput(ground: HTMLElement): () => void {
  const light = appendElement(ground, 'block-copy-light')
  return () => light.remove()
}

function addCopyButton(elements: BlockElements, block: CommandBlock, face: BlockFace): void {
  const { texts } = face
  const copyOutput = block.end ? texts.copyOutput : texts.copySoFar
  elements.copyButton = createCopyButton(
    { ...texts, copyOutput },
    { copy: () => face.onCopyClick(block), light: () => lightOutput(elements.ground) },
  )
  elements.labels.prepend(elements.copyButton)
  elements.labelsWidth = null
}

function createLabels(over: HTMLElement, block: CommandBlock, face: BlockFace): HTMLElement {
  const labels = appendElement(over, 'block-labels')
  if (block.starter === 'agent') appendElement(labels, 'block-agent', face.texts.agent)
  if (isFailedBlock(block)) {
    appendElement(labels, 'block-exit-code', face.texts.exitCode(block.exitCode ?? 0))
  }
  return labels
}

function classesOf({ block, isPointedAt }: DrawnBlock): string {
  const isFailed = isFailedBlock(block)
  const flags = { failed: isFailed, agent: block.starter === 'agent', hot: isPointedAt }
  return Object.entries(flags)
    .filter(([, isSet]) => isSet)
    .map(([name]) => ` ${name}`)
    .join('')
}

function placeBlock(elements: BlockElements, drawn: DrawnBlock, cellHeight: number): void {
  const classes = classesOf(drawn)
  elements.ground.className = `block-ground${classes}`
  elements.labels.className = `block-labels${classes}`
  elements.ground.style.top = `${drawn.row * cellHeight}px`
  elements.ground.style.height = `${drawn.rows * cellHeight}px`
  elements.ground.style.setProperty('--output-top', `${drawn.outputRow * cellHeight}px`)
  if (!elements.labels.childElementCount) return
  const row = drawn.row + drawn.labelRow(elements.labelsWidth ?? 0)
  elements.labels.style.top = `${row * cellHeight}px`
  elements.labels.style.height = `${cellHeight}px`
}

/**
 * Measures the new labels in one go, before anything moves. A measure after each move made
 * the browser lay the page out once per block, on every frame of a scroll.
 */
function measureLabels(all: Iterable<BlockElements>): void {
  for (const elements of all) elements.labelsWidth ??= elements.labels.offsetWidth
}

/**
 * Puts one layer behind the terminal in `container` and one over it. Decorations of
 * xterm.js would not do: they color the first row alone, and go when that leaves the
 * screen. Beside the terminal, a click on a layer never gets to the program in it.
 *
 * @example createBlockLayers(container, { texts, onCopyClick }).draw(blocks, 17)
 */
export function createBlockLayers(container: HTMLElement, face: BlockFace): BlockLayers {
  container.classList.add('terminal-with-blocks')
  const under = appendElement(container, 'block-layer under')
  const over = appendElement(container, 'block-layer over')
  // Keyed by value: a block that changed is another one, and gets new elements.
  const drawn = new Map<CommandBlock, BlockElements>()
  const createElements = (block: CommandBlock): BlockElements => {
    const ground = appendElement(under, 'block-ground')
    const labels = createLabels(over, block, face)
    const elements: BlockElements = { ground, labels, copyButton: null, labelsWidth: null }
    drawn.set(block, elements)
    return elements
  }
  const removeAllBut = (blocks: ReadonlySet<CommandBlock>) => {
    for (const [block, { ground, labels }] of drawn) {
      if (blocks.has(block)) continue
      ground.remove()
      labels.remove()
      drawn.delete(block)
    }
  }
  return {
    draw: (blocks, cellHeight) => {
      removeAllBut(new Set(blocks.map(({ block }) => block)))
      const placed = blocks.map(({ block, canCopy }) => {
        const elements = drawn.get(block) ?? createElements(block)
        if (canCopy && !elements.copyButton) addCopyButton(elements, block, face)
        return elements
      })
      measureLabels(placed)
      for (const [index, elements] of placed.entries()) {
        placeBlock(elements, blocks[index] as DrawnBlock, cellHeight)
      }
    },
    dispose: () => {
      under.remove()
      over.remove()
    },
  }
}
