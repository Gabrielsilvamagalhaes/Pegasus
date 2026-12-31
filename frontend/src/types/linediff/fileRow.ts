/** What a row of files tells of a file, besides its name. */
export interface FileRowFacts {
  name: string
  hasLines?: boolean
  added?: number
  removed?: number
  /** Such as its size, at the end of the row. */
  detail: string
  /** A few words on what the file is. */
  note?: string
  isWarning?: boolean
}
