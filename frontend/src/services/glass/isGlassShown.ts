import type { InjectionKey, Ref } from 'vue'

/**
 * Injects whether the theme of the window is of glass. A part that is mounted alone, as in
 * a test, has none.
 *
 * @example const isGlass = inject(isGlassShownKey, ref(false))
 */
export const isGlassShownKey: InjectionKey<Readonly<Ref<boolean>>> = Symbol('IsGlassShown')
