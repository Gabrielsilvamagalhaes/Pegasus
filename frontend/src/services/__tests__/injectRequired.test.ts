import { mount } from '@vue/test-utils'
import { expect, test } from 'vitest'
import { defineComponent, h, type InjectionKey } from 'vue'
import { injectRequired } from '../injectRequired'

const greetingKey: InjectionKey<string> = Symbol('Greeting')
const Greeter = defineComponent({
  setup() {
    const greeting = injectRequired(greetingKey)
    return () => h('p', greeting)
  },
})

test('returns the provided service', () => {
  const wrapper = mount(Greeter, { global: { provide: { [greetingKey as symbol]: 'hello' } } })
  expect(wrapper.text()).toBe('hello')
})

test('names the missing service', () => {
  expect(() => mount(Greeter)).toThrow('missing service: Symbol(Greeting)')
})
