import type { HexColor } from '../../types/themes/theme'

/** The contrast that WCAG asks of a text. */
export const readableContrast = 4.5

type Channels = [red: number, green: number, blue: number]

function channelsOf(color: HexColor): Channels {
  const channel = (start: number) => Number.parseInt(color.slice(start, start + 2), 16)
  return [channel(1), channel(3), channel(5)]
}

/**
 * Reads what someone typed or a file has. Null for anything but six digits.
 *
 * @example hexColorOf('#12161F') // '#12161f'
 */
export function hexColorOf(typed: unknown): HexColor | null {
  if (typeof typed !== 'string' || !/^#[0-9a-f]{6}$/i.test(typed)) return null
  return typed.toLowerCase() as HexColor
}

/**
 * Goes from one color towards another, 0 being the first and 1 the second.
 *
 * @example mixColors('#000000', '#ffffff', 0.5) // '#808080'
 */
export function mixColors(from: HexColor, to: HexColor, share: number): HexColor {
  const end = channelsOf(to)
  const mixed = channelsOf(from).map((value, at) => value + ((end[at] ?? 0) - value) * share)
  return `#${mixed.map((value) => Math.round(value).toString(16).padStart(2, '0')).join('')}`
}

/**
 * The parts of a color from 0 to 1, as a shader takes them.
 *
 * @example redGreenBlue('#ff0000') // [1, 0, 0]
 */
export function redGreenBlue(color: HexColor): Channels {
  return channelsOf(color).map((value) => value / 255) as Channels
}

/** The relative luminance of WCAG, from 0 for black to 1 for white. */
function luminanceOf(color: HexColor): number {
  const [red, green, blue] = channelsOf(color).map((value) => {
    const share = value / 255
    return share <= 0.04045 ? share / 12.92 : ((share + 0.055) / 1.055) ** 2.4
  }) as Channels
  return 0.2126 * red + 0.7152 * green + 0.0722 * blue
}

/**
 * How well two colors are told apart, from 1 to 21, as WCAG counts it.
 *
 * @example contrastOf('#000000', '#ffffff') // 21
 */
export function contrastOf(first: HexColor, second: HexColor): number {
  const [low, high] = [luminanceOf(first), luminanceOf(second)].sort((a, b) => a - b)
  return ((high ?? 0) + 0.05) / ((low ?? 0) + 0.05)
}

/** The contrast with the one of `grounds` on which `color` is hardest to read. */
export function lowestContrast(color: HexColor, grounds: readonly HexColor[]): number {
  return Math.min(...grounds.map((ground) => contrastOf(color, ground)))
}

/**
 * Whether dark text is what reads on this color.
 *
 * @example isLightColor('#ffffff') // true
 */
export function isLightColor(color: HexColor): boolean {
  return contrastOf(color, '#000000') > contrastOf(color, '#ffffff')
}

/**
 * The color nearest to `from`, on the way to `towards`, that has `contrast` with each of
 * `grounds`. Gives `towards` when none has.
 *
 * @example readableColor('#3a5a9c', '#ffffff', ['#12161f'], 4.5)
 */
export function readableColor(
  from: HexColor,
  towards: HexColor,
  grounds: readonly HexColor[],
  contrast = readableContrast,
): HexColor {
  for (let step = 0; step < 50; step++) {
    const color = mixColors(from, towards, step / 50)
    if (lowestContrast(color, grounds) >= contrast) return color
  }
  return towards
}
