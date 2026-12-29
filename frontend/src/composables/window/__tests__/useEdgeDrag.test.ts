import { expect, test } from 'vitest'
import { type DraggedEdge, useEdgeDrag } from '../useEdgeDrag'

function dragPanel(edge: DraggedEdge) {
  const panel = { size: 300, done: 0 }
  const drag = useEdgeDrag(edge, {
    shownSize: () => panel.size,
    resize: (pixels) => {
      panel.size = pixels
    },
    done: () => panel.done++,
  })
  const at = (clientX: number, clientY: number, button = 0) =>
    new PointerEvent('pointermove', { clientX, clientY, button })
  const key = (name: string) => drag.onHandleKey(new KeyboardEvent('keydown', { key: name }))
  return { panel, drag, at, key }
}

test('the bottom edge follows the pointer down, and the left one to the left', () => {
  const below = dragPanel('bottom')
  below.drag.onHandleDown(below.at(0, 500))
  below.drag.onHandleMove(below.at(90, 540))
  expect(below.panel.size).toBe(340)
  const beside = dragPanel('left')
  beside.drag.onHandleDown(beside.at(500, 0))
  beside.drag.onHandleMove(beside.at(460, 90))
  expect(beside.panel.size).toBe(340)
})

test('is done once, when the pointer is let go', () => {
  const { panel, drag, at } = dragPanel('bottom')
  drag.onHandleUp()
  drag.onHandleMove(at(0, 900))
  expect(panel).toEqual({ size: 300, done: 0 })
  drag.onHandleDown(at(0, 500))
  expect(drag.isDragging.value).toBe(true)
  drag.onHandleUp()
  expect([panel.done, drag.isDragging.value]).toEqual([1, false])
})

test('another button of the mouse drags nothing', () => {
  const { drag, at } = dragPanel('bottom')
  drag.onHandleDown(at(0, 0, 2))
  expect(drag.isDragging.value).toBe(false)
})

test('the arrows of its own direction move an edge', () => {
  const { panel, key } = dragPanel('bottom')
  key('ArrowDown')
  expect(panel).toEqual({ size: 316, done: 1 })
  key('ArrowUp')
  key('ArrowLeft')
  expect(panel).toEqual({ size: 300, done: 2 })
})
