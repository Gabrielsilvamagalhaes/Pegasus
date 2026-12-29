/** A mark without anything to say but where it is. */
interface PlainMark {
  kind: 'line_started' | 'command_started'
}

/** Where the output of a command of the agent ends. */
interface CommandEndMark {
  kind: 'command_ended'
  exitCode: number | null
}

/**
 * Where the shell draws a new prompt. The exit code is of the line before it, or older
 * when that line ran nothing. The directory is empty when it is not known.
 */
interface PromptMark {
  kind: 'prompt'
  exitCode: number | null
  directory: string
  /** Something was typed before the prompt, or nobody knows. It is then drawn with that. */
  mayHaveInput?: boolean
}

/**
 * A place in the output that the shell told the backend about: `offset` bytes into the
 * chunk it came with. A `line_started` is of the user, a `command_started` of the agent.
 */
export type CommandMark = { offset: number } & (PlainMark | CommandEndMark | PromptMark)
