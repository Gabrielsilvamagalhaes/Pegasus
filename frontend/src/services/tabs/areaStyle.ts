import type { AreaBox } from '../../types/tabs/split'

/** Places an element in the workspace. */
export type AreaStyle = Record<'left' | 'top' | 'width' | 'height', string>

const percent = (part: number): string => `${Number((part * 100).toFixed(3))}%`

/** Of the height over the bar of the session, which all terminals share. */
const ofHeight = (part: number): string =>
  `calc((100% - var(--session-bar)) * ${Number(part.toFixed(5))})`

/**
 * The style of what takes a part of the terminals' area, in an element as large as the
 * workspace.
 *
 * @example areaStyle({ left: 0.5, top: 0, width: 0.5, height: 1 }).left // '50%'
 */
export function areaStyle({ left, top, width, height }: AreaBox): AreaStyle {
  return {
    left: percent(left),
    top: ofHeight(top),
    width: percent(width),
    height: ofHeight(height),
  }
}
