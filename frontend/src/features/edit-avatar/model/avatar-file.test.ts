import { expect, it } from 'vitest'

import { maxAvatarBytes, validateAvatarFile } from './avatar-file'

it.each(['image/jpeg', 'image/png', 'image/webp'])('accepts %s up to 10 MiB', (type) => {
  expect(
    validateAvatarFile(new File([new Uint8Array(maxAvatarBytes)], 'avatar', { type })),
  ).toBeUndefined()
})

it('rejects unsupported, empty and oversized files', () => {
  expect(validateAvatarFile(new File(['x'], 'avatar.svg', { type: 'image/svg+xml' }))).toMatch(
    /JPEG/,
  )
  expect(validateAvatarFile(new File([], 'avatar.png', { type: 'image/png' }))).toMatch(/пуст/)
  expect(
    validateAvatarFile(
      new File([new Uint8Array(maxAvatarBytes + 1)], 'avatar.png', { type: 'image/png' }),
    ),
  ).toMatch(/10 МиБ/)
})
