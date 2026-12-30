import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import { createTranslations } from '../../../locales/createTranslations'
import { connection } from '../../../services/database/__tests__/databaseFixtures'
import { useDatabaseStore } from '../../../stores/database/useDatabaseStore'
import MysqlLogo from '../../icons/MysqlLogo.vue'
import ViewTabItem from '../ViewTabItem.vue'

describe('ViewTabItem', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('shows a database by its name, its place and the logo of MySQL', () => {
    useDatabaseStore().put(connection())

    const wrapper = mount(ViewTabItem, {
      props: {
        view: { kind: 'database', viewId: 'database:c-1', connectionId: 'c-1' },
        active: false,
      },
      global: { plugins: [createTranslations()] },
    })

    expect(wrapper.text()).toContain('storefront')
    expect(wrapper.text()).toContain('MySQL, direct')
    expect(wrapper.findComponent(MysqlLogo).exists()).toBe(true)
  })
})
