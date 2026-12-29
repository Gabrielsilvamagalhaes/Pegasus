/** The side of a kept icon: 20 pixels on a screen with three times the pixels. */
const iconSide = 64

/** Where a picture goes in a square. */
export interface PlacedPicture {
  x: number
  y: number
  width: number
  height: number
}

/**
 * Fits a picture whole in the middle of a square. An SVG file may have no size, and
 * then fills it.
 *
 * @example fitInSquare(200, 100, 64) // { x: 0, y: 16, width: 64, height: 32 }
 */
export function fitInSquare(width: number, height: number, side: number): PlacedPicture {
  if (!width || !height) return { x: 0, y: 0, width: side, height: side }
  const scale = side / Math.max(width, height)
  const fitted = { width: width * scale, height: height * scale }
  return { ...fitted, x: (side - fitted.width) / 2, y: (side - fitted.height) / 2 }
}

function notAnImage(): Error {
  const detail = 'invalid image: expected a PNG or SVG file that can be drawn'
  return new Error(detail, { cause: { code: 'hosticons.not_image', detail, params: {} } })
}

async function loadPicture(url: string): Promise<HTMLImageElement> {
  const picture = new Image()
  // Not decode(), which refuses an SVG without a size in WebKit.
  await new Promise<void>((resolve, reject) => {
    picture.onload = () => resolve()
    picture.onerror = () => reject(notAnImage())
    picture.src = url
  })
  return picture
}

/**
 * Draws an image into a small PNG. A file is only ever shown through this copy, so
 * what else an SVG holds goes nowhere.
 *
 * @example const png = await drawIconImage('data:image/svg+xml;base64,…')
 */
export async function drawIconImage(url: string): Promise<string> {
  const picture = await loadPicture(url)
  const canvas = document.createElement('canvas')
  canvas.width = iconSide
  canvas.height = iconSide
  const pen = canvas.getContext('2d')
  if (!pen) throw notAnImage()
  const { x, y, width, height } = fitInSquare(picture.naturalWidth, picture.naturalHeight, iconSide)
  pen.imageSmoothingQuality = 'high'
  pen.drawImage(picture, x, y, width, height)
  return canvas.toDataURL('image/png')
}
