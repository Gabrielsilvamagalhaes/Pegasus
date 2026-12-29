/** The commands that the terminals of a host suggest. Both lists have the latest first. */
export interface SuggestedCommands {
  /** Those that the user added in the settings of the host. They are suggested first. */
  added: readonly string[]
  /** Those that ran and that the user did not add. */
  ran: readonly string[]
}
