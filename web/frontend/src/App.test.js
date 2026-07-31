import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createRouter, createMemoryHistory } from 'vue-router'
import App from './App.vue'
import routes from './router/routes'

describe('App navigation', () => {
  it('renders the sidebar with all nav links', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    router.push('/')
    await router.isReady()

    const wrapper = mount(App, { global: { plugins: [router] } })

    const labels = wrapper.findAll('.nav-link').map((el) => el.text())
    expect(labels).toEqual(['Dashboard', 'Live Feed', 'Alerts', 'Rules', 'Settings'])
  })

  it('navigates to the Rules page', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes })
    router.push('/')
    await router.isReady()

    const wrapper = mount(App, { global: { plugins: [router] } })
    await router.push('/rules')
    await wrapper.vm.$nextTick()

    expect(wrapper.text()).toContain('Rules')
  })
})
