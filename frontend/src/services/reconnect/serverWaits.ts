import { offlineCheckWait, retryPatience, waitAfter } from './retrySchedule'

/** The next try to reach one server, for all the tabs that lost it. */
interface ServerWait {
  /** How often in a row it did not answer. */
  tries: number
  retryAt: number
  /** For how many more milliseconds it may not answer. */
  patience: number
  isBusy: boolean
}

function freshWait(now: number): ServerWait {
  return { tries: 0, retryAt: now, patience: retryPatience, isBusy: false }
}

/**
 * When to try each server again. It has no clock of its own: every moment is an argument,
 * in milliseconds.
 *
 * @example waits.begin('web-1:22', now); for (const server of waits.due(now)) connect(server)
 */
export class ServerWaits {
  private readonly waits = new Map<string, ServerWait>()

  /** Tries a server at once, and again from the shortest wait. One that is busy goes on. */
  begin(server: string, now: number): void {
    const isBusy = this.waits.get(server)?.isBusy ?? false
    this.waits.set(server, { ...freshWait(now), isBusy })
  }

  /** The same for all of them, as when the network is back or the computer woke up. */
  beginAll(now: number): void {
    for (const server of [...this.waits.keys()]) this.begin(server, now)
  }

  /** There is no network, or so the system says: nothing is tried for a while. */
  holdAll(now: number): void {
    for (const wait of this.waits.values()) wait.retryAt = now + offlineCheckWait
  }

  noteAsking(server: string): void {
    this.change(server, { isBusy: true })
  }

  /** It answered, so the next tab may connect at once. */
  noteAnswer(server: string, now: number): void {
    this.change(server, { ...freshWait(now) })
  }

  noteSilence(server: string, now: number, isOnline: boolean): void {
    const tries = (this.waits.get(server)?.tries ?? 0) + 1
    const wait = isOnline ? waitAfter(tries) : offlineCheckWait
    this.change(server, { tries, retryAt: now + wait, isBusy: false })
  }

  /** Takes the time in which nobody answered, and returns who was silent for too long. */
  spendPatience(elapsed: number): string[] {
    const silent: string[] = []
    for (const [server, wait] of this.waits) {
      wait.patience -= elapsed
      if (wait.patience <= 0 && !wait.isBusy) silent.push(server)
    }
    return silent
  }

  due(now: number): string[] {
    const isDue = ({ isBusy, retryAt }: ServerWait) => !isBusy && retryAt <= now
    return [...this.waits].filter(([, wait]) => isDue(wait)).map(([server]) => server)
  }

  /** When the server is tried next, or null while that happens. */
  nextTry(server: string, now: number): number | null {
    const wait = this.waits.get(server)
    return !wait || wait.isBusy || wait.retryAt <= now ? null : wait.retryAt
  }

  /** Forgets the servers that no tab waits for. */
  keepOnly(servers: ReadonlySet<string>): void {
    for (const [server, { isBusy }] of [...this.waits]) {
      if (!servers.has(server) && !isBusy) this.waits.delete(server)
    }
  }

  private change(server: string, changes: Partial<ServerWait>): void {
    const wait = this.waits.get(server)
    if (wait) Object.assign(wait, changes)
  }
}
