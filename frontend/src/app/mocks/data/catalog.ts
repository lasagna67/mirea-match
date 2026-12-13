import { goalOptions, interestOptions, skillOptions } from '@/entities/profile'
import type { components } from '@/shared/api'

const id = (index: number) => `cbd8e3dc-22a3-4f48-a0b5-${String(index).padStart(12, '0')}`

export const mockCatalog: {
  tags: components['schemas']['Tag'][]
  goals: components['schemas']['CatalogTerm'][]
} = {
  tags: [
    ...interestOptions.map((title, index) => ({
      id: id(index + 1),
      title,
      scope: 'GLOBAL' as const,
      type: 'INTEREST' as const,
    })),
    ...skillOptions.map((title, index) => ({
      id: id(index + 101),
      title,
      scope: 'GLOBAL' as const,
      type: 'SKILL' as const,
    })),
  ],
  goals: goalOptions.map((title, index) => ({ id: id(index + 201), title, scope: 'GLOBAL' })),
}
