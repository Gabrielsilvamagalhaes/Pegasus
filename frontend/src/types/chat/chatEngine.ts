/** A model Claude Code offers. Model in internal/claudecode. */
export interface ChatModel {
  /** Empty for the one Claude Code uses on this computer when none is chosen. */
  value: string
  name: string
  /** What Claude Code says about it, or empty. */
  note: string
  /** Its levels of effort, the lowest first. Empty when it has none. */
  efforts: readonly string[]
}

/** What answers in the chat. Empty is as Claude Code has it on this computer. */
export interface ChatEngine {
  /** The `value` of a model. */
  model: string
  effort: string
}
