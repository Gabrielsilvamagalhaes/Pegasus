import type { IconName } from '../../components/icons/iconShapes'

/** One line the user can pick with the pointer or the keyboard. */
export interface PickerOption {
  /** Unique in its list. */
  key: string
  title: string
  /** What tells options with alike titles apart, such as user@address. */
  detail?: string
  /** Shown at the end of the line. */
  notes?: readonly string[]
  icon?: IconName | 'claude'
}
