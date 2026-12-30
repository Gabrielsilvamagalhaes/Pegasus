import type { FrameClock } from '../frameLoop'

/** Frames that come when a test says so. */
export class FakeFrameClock implements FrameClock {
  now = 0
  private waiting: ((now: number) => void) | null = null

  get isAwaited(): boolean {
    return this.waiting !== null
  }

  request(callback: (now: number) => void): number {
    this.waiting = callback
    return 1
  }

  cancel(): void {
    this.waiting = null
  }

  /** Gives up to `count` frames, each `gap` milliseconds after the last. */
  run(count: number, gap = 16): void {
    for (let given = 0; given < count && this.waiting; given += 1) {
      const callback = this.waiting
      this.waiting = null
      this.now += gap
      callback(this.now)
    }
  }
}
