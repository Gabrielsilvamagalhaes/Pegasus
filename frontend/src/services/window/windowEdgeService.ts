import type { WindowEdge } from '../../types/window/windowEdge'

/** Cuts the corners of the window, which has no frame of the system. */
export interface WindowEdgeService {
  setEdge(edge: WindowEdge): Promise<void>
}

/** The functions Wails generates for WindowEdgeService in internal/app. */
export interface WindowEdgeBindings {
  SetEdge(edge: WindowEdge): PromiseLike<void>
}

/**
 * Creates the WindowEdgeService that talks to the Go backend.
 *
 * @example createWailsWindowEdgeService(windowEdgeBindings)
 */
export function createWailsWindowEdgeService(bindings: WindowEdgeBindings): WindowEdgeService {
  return { setEdge: async (edge) => bindings.SetEdge(edge) }
}
