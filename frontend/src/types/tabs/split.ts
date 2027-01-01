import type { TabId } from './tab'

/** How two parts of a split stand: beside each other, or one under the other. */
export type SplitWay = 'row' | 'column'

/** Two parts of the screen. `share` is how much the first one takes, from 0 to 1. */
export interface SplitNode {
  way: SplitWay
  share: number
  first: SplitLayout
  second: SplitLayout
}

/** What shows together: one terminal, or a split of two parts. */
export type SplitLayout = TabId | SplitNode

/** Where a terminal goes, or is, from another one. */
export type SplitSide = 'left' | 'right' | 'up' | 'down'

/** A terminal and the side of it that another one takes. */
export interface SplitPlace {
  tabId: TabId
  side: SplitSide
}

/** A part of the terminals' area, each number from 0 to 1 of the whole. */
export interface AreaBox {
  left: number
  top: number
  width: number
  height: number
}

/** The way from the whole layout to a split in it. */
export type SplitPath = readonly ('first' | 'second')[]

/** The line between the two parts of a split, which are in `box`. */
export interface SplitLine {
  path: SplitPath
  way: SplitWay
  share: number
  box: AreaBox
}

/** Where a layout puts each terminal, and the lines between them. */
export interface SplitBoxes {
  panes: Map<TabId, AreaBox>
  lines: SplitLine[]
}

/** How many terminals fit side by side. */
export const mostPanes = 4

/** Stands in a layout for the terminal that the user is choosing. No tab has it. */
export const newPaneId: TabId = 'new-pane'
