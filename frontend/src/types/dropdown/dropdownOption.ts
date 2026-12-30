/** What a dropdown gives when one of its lines is chosen. */
export type DropdownValue = string | number

/** One line of a dropdown. */
export interface DropdownOption<Value extends DropdownValue = DropdownValue> {
  /** Unique in its list. */
  value: Value
  text: string
}
