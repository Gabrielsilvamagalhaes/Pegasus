import type { InjectionKey } from 'vue'
import type { GlassPane, GlassPaneKind, GlassScene } from '../../types/glass/glassPane'
import { glassFragmentShader, glassVertexShader, mostPanes } from './glassShader'

/** The part of the window that a canvas covers, and how finely it is drawn. */
export interface GlassFrame {
  x: number
  y: number
  width: number
  height: number
  /** Pixels of the canvas for each of the window. */
  ratio: number
  /** Without the wallpaper around the panes, for what floats over text. */
  isOver: boolean
  /** Whether the panes darken what is around them. */
  hasShadow: boolean
}

/** Draws panes of glass on one canvas. */
export interface GlassPainter {
  paint(scene: GlassScene, panes: readonly GlassPane[], frame: GlassFrame): void
  dispose(): void
}

/** Null when the canvas cannot be drawn on by the graphics card. */
export type CreateGlassPainter = (canvas: HTMLCanvasElement) => GlassPainter | null

const kindNumbers: Record<GlassPaneKind, number> = { cap: 0, side: 1, content: 2, over: 3 }
const roundest: Record<GlassPaneKind, number> = { cap: 16, side: 22, content: 22, over: 22 }

const uniformNames = [
  'size',
  'origin',
  'ratio',
  'high',
  'time',
  'isLight',
  'isOver',
  'hasShadow',
  'tint',
  'bend',
  'waves',
  'pointer',
  'ripple',
  'ground',
  'panes',
  'looks',
  'count',
] as const

type Uniforms = Record<(typeof uniformNames)[number], WebGLUniformLocation | null>

/**
 * The numbers that the shader takes for the panes: four for the place of each, and four for
 * its radius, kind and red.
 *
 * @example const { places, looks } = paneNumbers(panes)
 */
export function paneNumbers(panes: readonly GlassPane[]): {
  places: Float32Array
  looks: Float32Array
} {
  const places = new Float32Array(mostPanes * 4)
  const looks = new Float32Array(mostPanes * 4)
  panes.slice(0, mostPanes).forEach(({ rect, kind, isDanger }, index) => {
    const { x, y, width, height } = rect
    const radius = Math.min(roundest[kind], width / 2, height / 2)
    places.set([x, y, width, height], index * 4)
    looks.set([radius, kindNumbers[kind], isDanger ? 1 : 0, 0], index * 4)
  })
  return { places, looks }
}

function compileShader(gl: WebGLRenderingContext, type: number, source: string): WebGLShader {
  const shader = gl.createShader(type)
  if (!shader) throw new Error(`no shader of type ${type}; expected a live WebGL context`)
  gl.shaderSource(shader, source)
  gl.compileShader(shader)
  if (gl.getShaderParameter(shader, gl.COMPILE_STATUS)) return shader
  throw new Error(`glass shader did not compile: ${gl.getShaderInfoLog(shader)}`)
}

function linkProgram(gl: WebGLRenderingContext): WebGLProgram {
  const program = gl.createProgram()
  gl.attachShader(program, compileShader(gl, gl.VERTEX_SHADER, glassVertexShader))
  gl.attachShader(program, compileShader(gl, gl.FRAGMENT_SHADER, glassFragmentShader))
  gl.linkProgram(program)
  if (gl.getProgramParameter(program, gl.LINK_STATUS)) return program
  throw new Error(`glass shader did not link: ${gl.getProgramInfoLog(program)}`)
}

/** One triangle that reaches over all of the canvas. */
function coverCanvas(gl: WebGLRenderingContext, program: WebGLProgram): void {
  const place = gl.getAttribLocation(program, 'at')
  gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer())
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW)
  gl.enableVertexAttribArray(place)
  gl.vertexAttribPointer(place, 2, gl.FLOAT, false, 0, 0)
}

function fitCanvas(gl: WebGLRenderingContext, { width, height, ratio }: GlassFrame): void {
  const wide = Math.max(1, Math.round(width * ratio))
  const high = Math.max(1, Math.round(height * ratio))
  // Setting a size clears the canvas, also when it is the same one.
  if (gl.canvas.width !== wide) gl.canvas.width = wide
  if (gl.canvas.height !== high) gl.canvas.height = high
  gl.viewport(0, 0, wide, high)
}

function setScene(gl: WebGLRenderingContext, at: Uniforms, scene: GlassScene): void {
  gl.uniform2f(at.size, scene.width, scene.height)
  gl.uniform1f(at.time, scene.time)
  gl.uniform1f(at.isLight, scene.isLight ? 1 : 0)
  gl.uniform1f(at.tint, scene.tint)
  gl.uniform1f(at.bend, scene.bend)
  gl.uniform3fv(at.waves, scene.waves)
  gl.uniform3f(at.pointer, ...scene.pointer)
  gl.uniform3f(at.ripple, ...scene.ripple)
  gl.uniform3f(at.ground, ...scene.ground)
}

function setFrame(gl: WebGLRenderingContext, at: Uniforms, frame: GlassFrame): void {
  gl.uniform2f(at.origin, frame.x, frame.y)
  gl.uniform1f(at.ratio, frame.ratio)
  gl.uniform1f(at.high, gl.canvas.height)
  gl.uniform1f(at.isOver, frame.isOver ? 1 : 0)
  gl.uniform1f(at.hasShadow, frame.hasShadow ? 1 : 0)
}

function setPanes(gl: WebGLRenderingContext, at: Uniforms, panes: readonly GlassPane[]): void {
  const { places, looks } = paneNumbers(panes)
  gl.uniform4fv(at.panes, places)
  gl.uniform4fv(at.looks, looks)
  gl.uniform1i(at.count, Math.min(mostPanes, panes.length))
}

function painterOn(gl: WebGLRenderingContext): GlassPainter {
  const program = linkProgram(gl)
  gl.useProgram(program)
  coverCanvas(gl, program)
  const at = Object.fromEntries(
    uniformNames.map((name) => [name, gl.getUniformLocation(program, name)]),
  ) as Uniforms
  return {
    paint: (scene, panes, frame) => {
      fitCanvas(gl, frame)
      setScene(gl, at, scene)
      setFrame(gl, at, frame)
      setPanes(gl, at, panes)
      gl.drawArrays(gl.TRIANGLES, 0, 3)
    },
    dispose: () => gl.getExtension('WEBGL_lose_context')?.loseContext(),
  }
}

/**
 * Draws glass with WebGL. Null without it, and styles/glass.css then draws plainer glass.
 *
 * @example const painter = createWebglGlassPainter(canvas)
 */
export const createWebglGlassPainter: CreateGlassPainter = (canvas) => {
  // Kept after a drawing: a part of it is copied to the canvas of a menu.
  const gl = canvas.getContext('webgl', { antialias: false, preserveDrawingBuffer: true })
  if (!gl) return null
  try {
    return painterOn(gl)
  } catch (error) {
    console.info(JSON.stringify({ event: 'glass_painter_unavailable', reason: String(error) }))
    return null
  }
}

/**
 * Injects what draws the glass.
 *
 * @example const createPainter = inject(createGlassPainterKey, null)
 */
export const createGlassPainterKey: InjectionKey<CreateGlassPainter> = Symbol('CreateGlassPainter')
