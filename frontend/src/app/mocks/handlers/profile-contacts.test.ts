import { expect, it } from 'vitest'

import { apiClient } from '@/shared/api'
import { server } from '@/app/testing/server'
import { testOwnProfileHandlers } from './own-profile'

const endpoint = '/me/profile'
const headers = { 'X-Demo-Role': 'student' }

it.each(['telegram', 'portfolioUrl'] as const)(
  'rejects raw empty %s and accepts null and omission in the demo handler',
  async (field) => {
    for (const value of ['', ' ', field === 'telegram' ? '@anna' : 'https://example.org/anna']) {
      await expect(
        apiClient.patch(endpoint, { [field]: value }, { headers }),
      ).rejects.toMatchObject({
        status: 422,
        fields: expect.arrayContaining([expect.objectContaining({ field })]),
      })
    }
    const valid = { telegram: '@anna_dev', portfolioUrl: 'https://www.Behance.net/anna' }
    await apiClient.patch(endpoint, valid, { headers })
    expect((await apiClient.patch(endpoint, { bio: 'Описание' }, { headers })).data).toMatchObject(
      valid,
    )
    expect((await apiClient.patch(endpoint, { [field]: null }, { headers })).data[field]).toBeNull()
  },
)

it.each(['put', 'patch'] as const)(
  'validates contacts in real-contract MSW %s fixtures',
  async (method) => {
    const userId = 'cbd8e3dc-22a3-4f48-a0b5-d35b8b8dfc92'
    server.use(...testOwnProfileHandlers(userId, { userId, state: 'INCOMPLETE' }).handlers)
    const base = { tagIds: [], goalIds: [] }
    await expect(
      apiClient[method](endpoint, {
        ...base,
        telegram: '@Anna_BoT',
        portfolioUrl: 'https://github.com:443/anna',
      }),
    ).rejects.toMatchObject({
      status: 422,
      fields: expect.arrayContaining([
        expect.objectContaining({ field: 'telegram' }),
        expect.objectContaining({ field: 'portfolioUrl' }),
      ]),
    })
    const valid = { telegram: '@anna_dev', portfolioUrl: 'https://github.com/anna' }
    expect((await apiClient[method](endpoint, { ...base, ...valid })).data).toMatchObject(valid)
    expect((await apiClient[method](endpoint, base)).data).toMatchObject(
      method === 'put' ? { telegram: null, portfolioUrl: null } : valid,
    )
    expect(
      (await apiClient[method](endpoint, { ...base, telegram: null, portfolioUrl: null })).data,
    ).toMatchObject({ telegram: null, portfolioUrl: null })
  },
)
