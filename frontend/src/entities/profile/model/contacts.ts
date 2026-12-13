export const contactErrors = {
  telegram: 'Укажите @username: 5–32 латинские буквы, цифры или _, без окончания bot.',
  portfolioUrl:
    'Укажите HTTP(S)-ссылку до 2048 символов на GitHub, GitLab, Bitbucket, Behance, Dribbble, Figma, Kaggle, Habr, LinkedIn или hh.ru — без порта, логина, пробелов и обратного слеша.',
}

const portfolioHosts = new Set([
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
])

// Check the original authority: WHATWG URL normalizes away explicit default ports.
function validPortfolio(value: unknown) {
  if (
    typeof value !== 'string' ||
    [...value].length > 2048 ||
    /[\\ ]/.test(value) ||
    [...value].some((char) => char.charCodeAt(0) < 32 || char.charCodeAt(0) === 127)
  )
    return false
  const url = /^https?:\/\/([^/?#]+)([^?#]*)(?:\?[^#]*)?(?:#(.*))?$/i.exec(value)
  return Boolean(
    url &&
    portfolioHosts.has(url[1].toLowerCase().replace(/^www\./, '')) &&
    !/%(?![0-9a-f]{2})/i.test(url[2]) &&
    !/%(?![0-9a-f]{2})/i.test(url[3] ?? ''),
  )
}

// Omitted fields are unchanged; null clears them. Raw empty strings are invalid.
export function validateProfileContacts(values: { telegram?: unknown; portfolioUrl?: unknown }) {
  const errors: Partial<Record<keyof typeof contactErrors, string>> = {}
  const { telegram, portfolioUrl } = values
  if (
    telegram !== undefined &&
    telegram !== null &&
    (typeof telegram !== 'string' ||
      !/^@[A-Za-z0-9_]{5,32}$(?![\s\S])/.test(telegram) ||
      /bot$/i.test(telegram))
  ) {
    errors.telegram = contactErrors.telegram
  }
  if (portfolioUrl !== undefined && portfolioUrl !== null && !validPortfolio(portfolioUrl)) {
    errors.portfolioUrl = contactErrors.portfolioUrl
  }
  return errors
}
