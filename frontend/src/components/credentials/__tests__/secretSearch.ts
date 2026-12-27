import { vi } from 'vitest'
import type { ComponentInternalInstance, VNode } from 'vue'

/** The functions of Vue that create state, wherever the application calls them. */
const stateCreators = ['ref', 'shallowRef', 'reactive', 'shallowReactive', 'customRef'] as const

type VueModule = typeof import('vue')

/**
 * Replaces the state creators of Vue with ones that also put what they create
 * in `created`. State inside a composable is reachable in no other way: a
 * component exposes only what the composable returns.
 *
 * @example vi.mock('vue', async (original) => recordingVue(await original(), created))
 */
export function recordingVue(vue: VueModule, created: unknown[]): VueModule {
  const recording = stateCreators.map((name) => {
    const create = vue[name] as (...args: unknown[]) => unknown
    const record = (...args: unknown[]) => {
      const state = create(...args)
      created.push(state)
      return state
    }
    return [name, vi.fn(record)]
  })
  return { ...vue, ...Object.fromEntries(recording) }
}

/** What a component holds: its props, and everything its setup declares. */
function stateOf(instance: ComponentInternalInstance): unknown[] {
  // Not in the public type; test builds expose every binding of <script setup>.
  const { setupState } = instance as unknown as { setupState: Record<string, unknown> }
  return [instance.props, instance.attrs, { ...setupState }]
}

function childrenOf(node: VNode): VNode[] {
  if (node.component) return [node.component.subTree]
  return Array.isArray(node.children) ? node.children.filter(isVNodeLike) : []
}

function isVNodeLike(child: unknown): child is VNode {
  return typeof child === 'object' && child !== null && '__v_isVNode' in child
}

/**
 * The state of every component under `node`.
 *
 * @example holdsSecret(componentStates(wrapper.vm.$.subTree), 's3cret')
 */
export function componentStates(node: VNode): unknown[] {
  const own = node.component ? stateOf(node.component) : []
  return [...own, ...childrenOf(node).flatMap(componentStates)]
}

/**
 * Whether a string anywhere inside `root` contains `secret`. DOM nodes are
 * skipped: the field itself holds the secret while it is typed.
 *
 * @example expect(holdsSecret(created, 's3cret')).toBe(false)
 */
export function holdsSecret(root: unknown, secret: string, seen = new Set<unknown>()): boolean {
  if (typeof root === 'string') return root.includes(secret)
  if (typeof root !== 'object' || root === null || seen.has(root)) return false
  if (root instanceof Node || root instanceof Window) return false
  seen.add(root)
  const inside = root instanceof Map || root instanceof Set ? [...root].flat() : []
  if ('value' in root) inside.push(root.value)
  return [...inside, ...Object.values(root)].some((held) => holdsSecret(held, secret, seen))
}
