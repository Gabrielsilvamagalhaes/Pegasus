import { type ComputedRef, computed, type Ref, ref, type ShallowRef, shallowRef } from 'vue'
import type { SystemName } from '../../components/icons/systemLogos'
import { type CallFailure, readCallFailure } from '../../services/callFailure'
import type { HostIconService } from '../../services/hosticons/hostIconService'
import { useHostIconStore } from '../../stores/hosticons/useHostIconStore'
import {
  automaticIcon,
  type HostIcon,
  type HostSymbol,
  type SymbolTint,
} from '../../types/hosticons/hostIcon'
import type { HostId } from '../../types/hosts/host'
import type { HostFormSectionContext } from '../hosts/useHostForm'

/** The icon in the host form and how to choose another one. */
export interface HostIconChoice {
  icon: ComputedRef<HostIcon>
  tint: Ref<SymbolTint>
  failure: ShallowRef<CallFailure | null>
  useAutomatic(): void
  useSystem(name: SystemName): void
  useSymbol(name: HostSymbol): void
  /** Colors the symbols, and the chosen one with them. */
  useTint(tint: SymbolTint): void
  chooseImage(): Promise<void>
}

/**
 * Chooses the icon of a host, which is saved with the form.
 *
 * @example const choice = useHostIconChoice(service, useHostFormSection(), host?.id ?? null)
 */
export function useHostIconChoice(
  service: HostIconService,
  form: Pick<HostFormSectionContext, 'onSaved' | 'noteChange'>,
  id: HostId | null,
): HostIconChoice {
  const store = useHostIconStore()
  const chosen = shallowRef<HostIcon | null>(null)
  const icon = computed(() => chosen.value ?? store.iconOf(id).icon)
  const tint = ref<SymbolTint>((icon.value.tint || 'teal') as SymbolTint)
  const failure = shallowRef<CallFailure | null>(null)

  function use(changes: Partial<HostIcon>): void {
    failure.value = null
    chosen.value = { ...automaticIcon, ...changes }
    form.noteChange()
  }

  async function chooseImage(): Promise<void> {
    try {
      const image = await service.chooseImage()
      if (image) use({ kind: 'image', image })
    } catch (error) {
      failure.value = readCallFailure(error)
    }
  }

  form.onSaved(async (host) => {
    if (chosen.value) await store.save(service, host.id, chosen.value)
  })
  return {
    icon,
    tint,
    failure,
    useAutomatic: () => use({}),
    useSystem: (name) => use({ kind: 'system', name }),
    useSymbol: (name) => use({ kind: 'symbol', name, tint: tint.value }),
    useTint: (color) => {
      tint.value = color
      if (icon.value.kind === 'symbol') use({ ...icon.value, tint: color })
    },
    chooseImage,
  }
}
