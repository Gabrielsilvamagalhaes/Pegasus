import { onScopeDispose } from 'vue'
import type { LastConnectionService } from '../../services/hostcards/lastConnectionService'
import { useLastConnectionStore } from '../../stores/hostcards/useLastConnectionStore'

/**
 * Keeps the last connections in step with the backend while the cards are on the screen.
 *
 * @example useLastConnections(injectRequired(lastConnectionServiceKey))
 */
export function useLastConnections(service: LastConnectionService): void {
  const store = useLastConnectionStore()
  void store.load(service)
  onScopeDispose(service.onChanged(() => store.load(service)))
}
