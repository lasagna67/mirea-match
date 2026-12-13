import { expect, it } from 'vitest'

import { validateProfileContacts } from './contacts'

it.each([null, '@anna_dev', '@12345', `@${'a'.repeat(32)}`])('accepts Telegram %s', (telegram) => {
  expect(validateProfileContacts({ telegram })).toEqual({})
})

it.each([
  '',
  '@anna',
  'anna_dev',
  `@${'a'.repeat(33)}`,
  '@Anna_BoT',
  '@anna-dev',
  '@анна_дев',
  ' @anna_dev',
  '@anna_dev ',
  '@anna_dev\n',
  123,
])('rejects Telegram %s', (telegram) => {
  expect(validateProfileContacts({ telegram })).toHaveProperty('telegram')
})

it.each([
  'github.com',
  'gitlab.com',
  'bitbucket.org',
  'behance.net',
  'dribbble.com',
  'figma.com',
  'kaggle.com',
  'habr.com',
  'linkedin.com',
  'hh.ru',
])('accepts portfolio links on %s and its www alias', (host) => {
  for (const portfolioUrl of [
    `https://${host}/anna`,
    `HTTP://www.${host.toUpperCase()}/anna?tab=work#about`,
  ]) {
    expect(validateProfileContacts({ portfolioUrl })).toEqual({})
  }
})

it.each([
  '',
  'https://example.org/anna',
  'https://github.com.example.org/anna',
  'https://github.com@example.org/anna',
  'https://example.org@github.com/anna',
  'https://@github.com/anna',
  'https://github.com:443/anna',
  'http://github.com:80/anna',
  'https://github.com:1234/anna',
  'https://github.com./anna',
  'https://sub.github.com/anna',
  'https://github.com\\@example.org/anna',
  '//github.com/anna',
  'ftp://github.com/anna',
  ' https://github.com/anna',
  'https://github.com/anna ',
  'https://github.com/an na',
  'https://github.com/a\tb',
  'https://github.com/a\nb',
  'https://github.com/a\u0000b',
  'https://github.com/%GG',
  'https://github.com/#%GG',
  123,
])('rejects portfolio %s', (portfolioUrl) => {
  expect(validateProfileContacts({ portfolioUrl })).toHaveProperty('portfolioUrl')
})

it('matches Go rune lengths and path/query escape handling', () => {
  const url = 'https://github.com/' + '🧑'.repeat(2048 - 'https://github.com/'.length)
  expect(validateProfileContacts({ portfolioUrl: url })).toEqual({})
  expect(validateProfileContacts({ portfolioUrl: url + 'a' })).toHaveProperty('portfolioUrl')
  expect(validateProfileContacts({ portfolioUrl: 'https://github.com/anna?q=%GG' })).toEqual({})
  expect(validateProfileContacts({ portfolioUrl: 'https://github.com/%20anna#%D0%90' })).toEqual({})
})

it('preserves omitted fields and accepts explicit clearing', () => {
  expect(validateProfileContacts({})).toEqual({})
  expect(validateProfileContacts({ telegram: null, portfolioUrl: null })).toEqual({})
})
