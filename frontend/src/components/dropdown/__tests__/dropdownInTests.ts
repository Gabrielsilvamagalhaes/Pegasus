import { flushPromises, type VueWrapper } from '@vue/test-utils'

/** Opens the dropdown called `name` and returns the lines of its list, which is in the body. */
async function openedOptions(wrapper: VueWrapper, name: string): Promise<HTMLElement[]> {
  const field = wrapper.get(`[name=${name}]`)
  if (field.attributes('aria-expanded') !== 'true') await field.trigger('click')
  return [...document.querySelectorAll<HTMLElement>('[role=listbox] > [role=option]')]
}

/**
 * The texts in the dropdown called `name`, which is closed again.
 *
 * @example expect(await offeredTexts(wrapper, 'approval-timeout')).toContain('Never')
 */
export async function offeredTexts(wrapper: VueWrapper, name: string): Promise<string[]> {
  const texts = (await openedOptions(wrapper, name)).map((option) => option.textContent?.trim())
  await wrapper.get(`[name=${name}]`).trigger('click')
  return texts.map((text) => text ?? '')
}

/**
 * Chooses the option `text` of the dropdown called `name`, as a user does.
 *
 * @example await chooseOption(wrapper, 'audit-host', 'web-1')
 */
export async function chooseOption(wrapper: VueWrapper, name: string, text: string): Promise<void> {
  const options = await openedOptions(wrapper, name)
  const option = options.find(({ textContent }) => textContent?.trim() === text)
  if (!option) throw new Error(`no option ${text} in ${name}; expected one that it offers`)
  option.click()
  await flushPromises()
}
