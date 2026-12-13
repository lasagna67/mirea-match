import { HttpResponse } from 'msw'

export function mockPage<T>(
  items: T[],
  url: URL,
  identity: string,
  key: (item: T) => string,
  visible: (item: T) => boolean = () => true,
) {
  const params = new URLSearchParams(url.search)
  const cursor = params.get('cursor')
  const limit = Number(params.get('limit') ?? 20)
  params.delete('cursor')
  params.delete('limit')
  params.sort()
  const encode = (item: T) =>
    btoa(encodeURIComponent(JSON.stringify([identity, params.toString(), key(item)])))
  const start = cursor === null ? 0 : items.findIndex((item) => encode(item) === cursor) + 1
  if ((cursor !== null && start === 0) || !Number.isInteger(limit) || limit < 1 || limit > 100) {
    return HttpResponse.json(
      {
        error: {
          code: 'BAD_REQUEST',
          message: 'Некорректный курсор или размер страницы',
          requestId: crypto.randomUUID(),
        },
      },
      { status: 400 },
    )
  }
  const remaining = items.slice(start).filter(visible)
  const page = remaining.slice(0, limit)
  const last = page.at(-1)
  return HttpResponse.json({
    items: page,
    nextCursor: last && limit < remaining.length ? encode(last) : null,
  })
}
