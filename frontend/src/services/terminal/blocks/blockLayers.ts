import { type CommandBlock, hasOutput, isFailedBlock } from './commandBlocks'
import type { ShownBlock } from './shownBlocks'
import './commandBlocks.css'

/** What the interface says about a block, in the language of the user. */
export interface BlockTexts {
  agent: string
  copyOutput: string
  exitCode(code: number): string
}

/** A block to draw, with the row of its labels, counted from its first one on screen. */
export interface DrawnBlock extends ShownBlock {
  /** Tells where labels of this width go. */
  labelRow(labelsWidth: number): number
  isPointedAt: boolean
}

/** The two layers around the text of a terminal. */
export interface BlockLayers {
  draw(blocks: readonly DrawnBlock[], cellHeight: number): void
  dispose(): void
}

interface BlockElements {
  ground: HTMLElement
  labels: HTMLElement
  /** Measured once: what is in them never changes. Null until then. */
  labelsWidth: number | null
}

interface BlockFace {
  texts: BlockTexts
  onCopyClick(block: CommandBlock): void
}

// The icon of the button: two sheets.
const copyIcon =
  '<svg viewBox="0 0 16 16" width="12" height="12" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><rect x="5.5" y="5.5" width="8" height="8" rx="1.5"/><path d="M10.5 5.5v-2a1 1 0 0 0-1-1h-6a1 1 0 0 0-1 1v6a1 1 0 0 0 1 1h2"/></svg>'

function appendElement(parent: HTMLElement, className: string, text = ''): HTMLElement {
  const element = document.createElement('div')
  element.className = className
  element.textContent = text
  parent.append(element)
  return element
}

function createCopyButton(label: string, onClick: () => void): HTMLButtonElement {
  const button = document.createElement('button')
  button.type = 'button'
  button.name = 'copy-output'
  button.className = 'block-copy'
  button.tabIndex = -1
  button.innerHTML = copyIcon
  button.append(label)
  button.addEventListener('click', onClick)
  // The terminal keeps the focus.
  button.addEventListener('mousedown', (event) => event.preventDefault())
  return button
}

function createLabels(over: HTMLElement, block: CommandBlock, face: BlockFace): HTMLElement {
  const labels = appendElement(over, 'block-labels')
  if (hasOutput(block)) {
    labels.append(createCopyButton(face.texts.copyOutput, () => face.onCopyClick(block)))
  }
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
    const elements: BlockElements = {
      ground: appendElement(under, 'block-ground'),
      labels: createLabels(over, block, face),
      labelsWidth: null,
    }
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
      const placed = blocks.map((next) => drawn.get(next.block) ?? createElements(next.block))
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
