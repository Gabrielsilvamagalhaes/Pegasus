/** What runs on the server. `uptime` is in seconds. */
export interface ServerSystem {
  name: string
  kernel: string
  architecture: string
  uptime: number
}

/** `busy` and `total` count since the server started: two readings tell how busy it is. */
export interface CpuReading {
  /** Empty when the server does not tell. */
  model: string
  cores: number
  busy: number
  total: number
  /** The averages over 1, 5 and 15 minutes. */
  load: string[]
}

/** In bytes. */
export interface MemoryReading {
  total: number
  available: number
  swapTotal: number
  swapFree: number
}

/** A place that keeps files, in bytes. A part of `size` may be kept for root. */
export interface Filesystem {
  mountedOn: string
  device: string
  /** Empty when the server does not tell. */
  type: string
  size: number
  used: number
  free: number
}

/** One look at a server. */
export interface ServerReading {
  system: ServerSystem
  cpu: CpuReading
  memory: MemoryReading
  filesystems: Filesystem[]
  /** What the server said in place of its filesystems, or empty. */
  storageFailure: string
}

/** How much was in use at a time, from 0 to 1. */
export interface UsagePoint {
  /** Milliseconds since 1970. */
  at: number
  share: number
}

/** Where a server is hosted. All of it is empty when that is not known. */
export interface ServerRegion {
  /** A state where the provider names no city, and empty when only the country is known. */
  city: string
  /** A code of ISO 3166-1, such as "DE". */
  country: string
  /** Empty when Pegasus does not know the provider. */
  provider: string
  /** As the provider writes it, such as "fsn1". It may come without city and country. */
  code: string
  /** The country comes from the address of the server. */
  isEstimate: boolean
}
