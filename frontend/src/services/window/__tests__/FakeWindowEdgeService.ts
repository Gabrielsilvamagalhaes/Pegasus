import type { WindowEdge } from '../../../types/window/windowEdge'
import type { WindowEdgeService } from '../windowEdgeService'

/** Keeps the edges it was given. */
export class FakeWindowEdgeService implements WindowEdgeService {
  readonly edges: WindowEdge[] = []
  failure: Error | null = null

  async setEdge(edge: WindowEdge): Promise<void> {
    this.edges.push(edge)
    if (this.failure) throw this.failure
  }
}
