import type { HostIconKind, ListedHostIcon } from '../../types/hosticons/hostIcon'
import type { HostIconService } from './hostIconService'

/** An icon as the generated functions have it: the kind is a TS enum there. */
interface BoundIcon {
  kind: string
  name: string
  tint: string
  image: string
}

/** The functions of HostIconService in internal/app. */
export interface HostIconBindings {
  ListHostIcons(): PromiseLike<{ hostId: string; icon: BoundIcon; system: string }[] | null>
  SetHostIcon(id: string, icon: BoundIcon): PromiseLike<void>
  ChooseIconImage(): PromiseLike<string>
}

/** The part of the Wails event API this service uses. */
export interface HostIconEventSource {
  On(name: 'hosticons:changed', listener: () => void): () => void
}

/**
 * Creates the HostIconService that talks to the Go backend. `draw` turns the chosen
 * file into a small PNG.
 *
 * @example createWailsHostIconService(hostIconBindings, Events, drawIconImage)
 */
export function createWailsHostIconService(
  bindings: HostIconBindings,
  events: HostIconEventSource,
  draw: (url: string) => Promise<string>,
): HostIconService {
  return {
    list: async () => {
      const listed = (await bindings.ListHostIcons()) ?? []
      return listed.map(
        ({ hostId, icon, system }): ListedHostIcon => ({
          hostId,
          system,
          icon: { ...icon, kind: icon.kind as HostIconKind },
        }),
      )
    },
    save: async (id, icon) => bindings.SetHostIcon(id, icon),
    chooseImage: async () => {
      const chosen = await bindings.ChooseIconImage()
      return chosen && draw(chosen)
    },
    onChanged: (listener) => events.On('hosticons:changed', () => listener()),
  }
}
