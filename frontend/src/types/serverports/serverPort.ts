/** A port that listens on a server. `name` is its container or program, empty for unknown. */
export interface ServerPort {
  port: number
  /** Where the server itself reaches it. */
  address: string
  name: string
}

/** What the program behind a port speaks, empty for anything but a web page. */
export type PortScheme = 'http' | 'https' | ''

/** A port of a server that is open on this computer, as `localPort`. */
export interface OpenPort extends ServerPort {
  id: string
  localPort: number
  scheme: PortScheme
}
