import {
  type ComputedRef,
  computed,
  onScopeDispose,
  type Ref,
  ref,
  type ShallowRef,
  shallowRef,
  watch,
} from 'vue'
import type { AgentChangesService } from '../../services/agentchanges/agentChangesService'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { AgentChange } from '../../types/agentchanges/agentChange'
import { type ChangeEntry, changeEntriesOf } from './changeEntries'

/** A host that the list can be filtered by. */
export interface ChangedHost {
  id: string
  name: string
}

/** State of the list of agent changes. */
export interface AgentChangeList {
  /** Newest first, and only those of the chosen host. A copied folder is one entry. */
  entries: ComputedRef<ChangeEntry[]>
  /** How many files there are on every host. */
  total: ComputedRef<number>
  hosts: ComputedRef<ChangedHost[]>
  /** The host the list is filtered by, empty for every host. */
  hostId: Ref<string>
  /** The one the user chose, else the one that was the newest. */
  selected: ComputedRef<ChangeEntry | null>
  /** Whether the list was read once. */
  isRead: Ref<boolean>
  failure: Readonly<ShallowRef<CallFailure | null>>
  select(key: string): void
  reload(): Promise<void>
}

function hostsOf(changes: AgentChange[]): ChangedHost[] {
  const names = new Map<string, string>()
  for (const { hostId, hostName } of changes) {
    if (!names.has(hostId)) names.set(hostId, hostName)
  }
  return [...names].map(([id, name]) => ({ id, name }))
}

/** Reads the list now and whenever the backend says that it changed. */
function useReadChanges(service: AgentChangesService) {
  const all = shallowRef<AgentChange[]>([])
  const isRead = ref(false)
  const failure = shallowRef<CallFailure | null>(null)
  // The answer to an earlier question must not replace that of a later one.
  let latest = 0
  async function reload(): Promise<void> {
    const question = ++latest
    try {
      const found = await service.list()
      if (question !== latest) return
      all.value = found
      failure.value = null
      isRead.value = true
    } catch (error) {
      if (question === latest) failure.value = readCallFailure(error)
    }
  }
  onScopeDispose(service.onChanged(() => void reload()))
  void reload()
  return { all, isRead, failure, reload }
}

/**
 * The files that agents changed, kept in step with the backend.
 *
 * @example const { entries, selected, select } = useAgentChanges(service)
 */
export function useAgentChanges(service: AgentChangesService): AgentChangeList {
  const { all, ...reading } = useReadChanges(service)
  const hostId = ref('')
  const selectedKey = ref('')
  const entries = computed(() =>
    changeEntriesOf(all.value.filter((change) => !hostId.value || change.hostId === hostId.value)),
  )
  const selected = computed(
    () => entries.value.find(({ key }) => key === selectedKey.value) ?? entries.value[0] ?? null,
  )
  // A new change must not take the place of the one whose button is being pressed.
  watch(
    selected,
    (shown) => {
      if (shown) selectedKey.value = shown.key
    },
    { flush: 'sync' },
  )
  return {
    ...reading,
    entries,
    total: computed(() => all.value.length),
    hosts: computed(() => hostsOf(all.value)),
    hostId,
    selected,
    select: (key) => {
      selectedKey.value = key
    },
  }
}
