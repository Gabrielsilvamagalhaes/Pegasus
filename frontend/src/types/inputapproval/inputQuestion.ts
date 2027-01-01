import type { ApprovalPart } from '../approval/approval'

/** The keys an agent can press: session.InputKeyNames in Go. */
export const inputKeys = [
  'enter',
  'tab',
  'escape',
  'backspace',
  'delete',
  'up',
  'down',
  'left',
  'right',
  'home',
  'end',
  'page_up',
  'page_down',
  'f1',
  'f2',
  'f3',
  'f4',
  'f5',
  'f6',
  'f7',
  'f8',
  'f9',
  'f10',
  'ctrl+c',
  'ctrl+d',
] as const

export type InputKey = (typeof inputKeys)[number]

/** What the user is asked about an input: InputSummary in Go. */
export interface InputQuestion {
  /** Whether the screen changed under an earlier request for the same input. */
  isRepeated: boolean
  /** What is typed first, with what would hide in it escaped. It may be empty. */
  text: ApprovalPart[]
  /** The keys pressed after the text, in order. */
  keys: InputKey[]
  /** The running command that reads the input. */
  command: ApprovalPart[]
  /** The parts of the screen in reverse video, from the top. */
  marked: ApprovalPart[][]
  /** The end of the screen, as the agent reads it. */
  screen: ApprovalPart[]
}
