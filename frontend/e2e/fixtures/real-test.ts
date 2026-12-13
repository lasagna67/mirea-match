import { test as base } from '@playwright/test'

export { expect } from '@playwright/test'

// The local Gateway fixture exercises HTTP cookies. Its WebSocket is replaced in browser tests.
export const test = base.extend({
  context: async ({ context }, runFixture) => {
    await context.routeWebSocket(/^wss?:\/\/localhost:(?:4174|4179)\/api\/v1\/ws\/chat$/, () => {})
    await runFixture(context)
  },
})
