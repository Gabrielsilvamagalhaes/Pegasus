import { defineStore } from 'pinia'
import { type ComputedRef, computed, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { isFound } from '../../composables/hosts/hostSearch'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostService } from '../../services/hosts/hostService'
import type { Host, HostDetails, HostId } from '../../types/hosts/host'

/** The host being edited, where `host: null` is a new one. */
export interface HostEditing {
  host: Host | null
  /** What is already known of a new one, such as the target of a typed connection. */
  draft?: Partial<HostDetails>
}

/**
 * Where the user asked for a connection. A card of the start screen shows by itself how it
 * goes, and for the rest a panel does, over the workspace.
 */
export type RequestPlace = 'panel' | 'card'

/** The filter of the list and what passes it. */
export interface HostFilterState {
  filter: Ref<string>
  visibleHosts: ComputedRef<Host[]>
}

/** What the user picked in the list: one host to edit, one to connect to. */
export interface HostSelectionState {
  editing: ShallowRef<HostEditing | null>
  requested: ShallowRef<Host | null>
  /** The requested host, null when its card shows how the connection goes. */
  panelHost: ComputedRef<Host | null>
  openEditor(host: Host | null, draft?: Partial<HostDetails>): void
  closeEditor(): void
  /** Closes the editor, which would otherwise cover the password prompt. */
  requestConnect(host: Host, place?: RequestPlace): void
  dismissRequest(): void
  /** Keeps the selection in step with a host that changed, or was deleted. */
  refreshSelection(id: HostId, saved: Host | null): void
}

/** The calls that change the list. */
export interface HostStoreActions {
  load(service: HostService): Promise<void>
  /** Creates when `id` is null. Rejects so the form can show why. */
  save(service: HostService, id: HostId | null, details: HostDetails): Promise<Host>
  remove(service: HostService, id: HostId): Promise<void>
}

type HostStoreState = HostFilterState &
  HostSelectionState & {
    hosts: ShallowRef<Host[]>
    failure: ShallowRef<CallFailure | null>
    /** Whether `hosts` was read at least once: an empty list before that says nothing. */
    isLoaded: Ref<boolean>
  }

function useHostFilter(hosts: Readonly<Ref<Host[]>>): HostFilterState {
  const filter = ref('')
  const visibleHosts = computed(() => hosts.value.filter((host) => isFound(host, filter.value)))
  return { filter, visibleHosts }
}

function refreshSelected(
  { editing, requested }: Pick<HostSelectionState, 'editing' | 'requested'>,
  id: HostId,
  saved: Host | null,
): void {
  if (requested.value?.id === id) requested.value = saved
  if (!saved && editing.value?.host?.id === id) editing.value = null
}

function useHostSelection(): HostSelectionState {
  const editing = shallowRef<HostEditing | null>(null)
  const requested = shallowRef<Host | null>(null)
  const place = ref<RequestPlace>('panel')
  return {
    editing,
    requested,
    panelHost: computed(() => (place.value === 'panel' ? requested.value : null)),
    openEditor: (host, draft) => {
      editing.value = { host, draft }
    },
    closeEditor: () => {
      editing.value = null
    },
    requestConnect: (host, from = 'panel') => {
      editing.value = null
      place.value = from
      requested.value = host
    },
    dismissRequest: () => {
      requested.value = null
    },
    refreshSelection: (id, saved) => refreshSelected({ editing, requested }, id, saved),
  }
}

async function loadHosts(state: HostStoreState, service: HostService): Promise<void> {
  state.failure.value = null
  try {
    state.hosts.value = await service.list()
    state.isLoaded.value = true
  } catch (error) {
    state.failure.value = readCallFailure(error)
  }
}

async function saveHost(
  state: HostStoreState,
  service: HostService,
  id: HostId | null,
  details: HostDetails,
): Promise<Host> {
  const saved = id ? await service.update(id, details) : await service.create(details)
  state.refreshSelection(saved.id, saved)
  await loadHosts(state, service)
  return saved
}

async function removeHost(state: HostStoreState, service: HostService, id: HostId): Promise<void> {
  try {
    await service.delete(id)
    state.refreshSelection(id, null)
    await loadHosts(state, service)
  } catch (error) {
    state.failure.value = readCallFailure(error)
  }
}

function hostActions(state: HostStoreState): HostStoreActions {
  return {
    load: (service) => loadHosts(state, service),
    save: (service, id, details) => saveHost(state, service, id, details),
    remove: (service, id) => removeHost(state, service, id),
  }
}

/**
 * The saved hosts, their filter and what the user picked. Actions take the
 * service, so nothing here reaches the backend on its own.
 *
 * @example const store = useHostStore(); await store.load(service)
 */
export const useHostStore = defineStore('hosts', (): HostStoreState & HostStoreActions => {
  const hosts = shallowRef<Host[]>([])
  const failure = shallowRef<CallFailure | null>(null)
  const isLoaded = ref(false)
  const state = { hosts, failure, isLoaded, ...useHostFilter(hosts), ...useHostSelection() }
  return { ...state, ...hostActions(state) }
})
