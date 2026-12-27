/** Whether the user blocked the agent: PanicStatus in Go. */
export interface PanicStatus {
  blocked: boolean
  /** False when the database could not be read or written: a restart may forget the block. */
  saved: boolean
}
