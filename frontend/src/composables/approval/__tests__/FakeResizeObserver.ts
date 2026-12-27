/** Tells what it observes when the test changed its size. */
export class FakeResizeObserver implements ResizeObserver {
  static readonly live = new Set<FakeResizeObserver>()

  constructor(private readonly listener: () => void) {}

  observe(): void {
    FakeResizeObserver.live.add(this)
  }

  unobserve(): void {}

  disconnect(): void {
    FakeResizeObserver.live.delete(this)
  }

  static resize(): void {
    for (const observer of FakeResizeObserver.live) observer.listener()
  }
}
