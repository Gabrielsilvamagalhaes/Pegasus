import { defineStore } from 'pinia'
import { type ComputedRef, computed, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostService } from '../../services/hosts/hostService'
import type { Host, HostDetails, HostId, HostTag } from '../../types/hosts/host'

/** The host being edited, where `host: null` is a new one. */
export interface HostEditing {
  host: Host | null
}

function matches(host: Host, name: string, tag: HostTag): boolean {
  const hasName = host.name.toLowerCase().includes(name.trim().toLowerCase())
  const hasTag = !tag || host.tags.some((own) => own.toLowerCase() === tag.toLowerCase())
  return hasName && hasTag
}

/** One entry per tag, compared without case as the backend does. */
function distinctTags(hosts: readonly Host[]): HostTag[] {
  const byLowerCase = new Map<string, HostTag>()
  for (const tag of hosts.flatMap((host) => host.tags)) byLowerCase.set(tag.toLowerCase(), tag)
  return [...byLowerCase.values()].sort((a, b) => a.localeCompare(b))
}

/** The filters of the list and what passes them. */
export interface HostFilterState {
  nameFilter: Ref<string>
  tagFilter: Ref<HostTag>
  allTags: ComputedRef<HostTag[]>
  visibleHosts: ComputedRef<Host[]>
  /** Keeps `tagFilter` on a tag the options still show. */
  syncTagFilter(): void
}

/** What the user picked in the list: one host to edit, one to connect to. */
export interface HostSelectionState {
  editing: ShallowRef<HostEditing | null>
  requested: ShallowRef<Host | null>
  openEditor(host: Host | null): void
  closeEditor(): void
  /** Closes the editor, which would otherwise cover the password prompt. */
  requestConnect(host: Host): void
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
  }

function useHostFilters(hosts: Readonly<Ref<Host[]>>): HostFilterState {
  const nameFilter = ref('')
  const tagFilter = ref<HostTag>('')
  const allTags = computed(() => distinctTags(hosts.value))
  const visibleHosts = computed(() =>
    hosts.value.filter((host) => matches(host, nameFilter.value, tagFilter.value)),
  )
  /** The spelling shown can change with the hosts, and a tag can disappear. */
  function syncTagFilter(): void {
    const wanted = tagFilter.value.toLowerCase()
    tagFilter.value = allTags.value.find((tag) => tag.toLowerCase() === wanted) ?? ''
  }
  return { nameFilter, tagFilter, allTags, visibleHosts, syncTagFilter }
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
  return {
    editing,
    requested,
    openEditor: (host) => {
      editing.value = { host }
    },
    closeEditor: () => {
      editing.value = null
    },
    requestConnect: (host) => {
      editing.value = null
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
    state.syncTagFilter()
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
 * The saved hosts, their filters and what the user picked. Actions take the
 * service, so nothing here reaches the backend on its own.
 *
 * @example const store = useHostStore(); await store.load(service)
 */
export const useHostStore = defineStore('hosts', (): HostStoreState & HostStoreActions => {
  const hosts = shallowRef<Host[]>([])
  const failure = shallowRef<CallFailure | null>(null)
  const state = { hosts, failure, ...useHostFilters(hosts), ...useHostSelection() }
  return { ...state, ...hostActions(state) }
})
