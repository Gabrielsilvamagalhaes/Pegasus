import { expect, test } from 'vitest'
import type { GlassPane } from '../../../types/glass/glassPane'
import { createWebglGlassPainter, paneNumbers } from '../glassPainter'
import { mostPanes } from '../glassShader'

const cap: GlassPane = {
  rect: { x: 10, y: 9, width: 118, height: 32 },
  kind: 'cap',
  isDanger: true,
}

test('a pane is as round as it can be, up to its kind', () => {
  const side: GlassPane = {
    rect: { x: 0, y: 48, width: 256, height: 700 },
    kind: 'side',
    isDanger: false,
  }
  const thin: GlassPane = { ...cap, rect: { ...cap.rect, height: 10 } }
  const { places, looks } = paneNumbers([cap, side, thin])
  expect([...places.slice(0, 8)]).toEqual([10, 9, 118, 32, 0, 48, 256, 700])
  expect([...looks.slice(0, 12)]).toEqual([16, 0, 1, 0, 22, 1, 0, 0, 5, 0, 1, 0])
})

test('leaves out more panes than the shader has room for', () => {
  const { places } = paneNumbers(Array.from({ length: mostPanes + 5 }, () => cap))
  expect(places).toHaveLength(mostPanes * 4)
})

test('is not there without WebGL', () => {
  const canvas = document.createElement('canvas')
  canvas.getContext = () => null
  expect(createWebglGlassPainter(canvas)).toBeNull()
})
