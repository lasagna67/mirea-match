import { AxiosError, AxiosHeaders } from 'axios'
import { expect, it } from 'vitest'

import { ApiRequestError, normalizeApiError } from './errors'

it('maps the API error DTO including metadata and field validation errors', () => {
  const config = { headers: new AxiosHeaders() }
  const fields = [{ field: 'bio', message: 'Обязательное поле' }]
  const error = new AxiosError('HTTP error', undefined, config, undefined, {
    status: 422,
    statusText: 'Unprocessable Entity',
    headers: {},
    config,
    data: {
      error: { code: 'VALIDATION_ERROR', message: 'Ошибка', requestId: 'request-1', fields },
    },
  })
  expect(normalizeApiError(error)).toMatchObject({
    status: 422,
    code: 'VALIDATION_ERROR',
    message: 'Ошибка',
    requestId: 'request-1',
    fields,
  })
})

it('normalizes network errors without treating them as HTTP responses', () => {
  expect(normalizeApiError(new AxiosError('Network Error'))).toMatchObject({
    code: 'NETWORK_ERROR',
    message: 'Network Error',
    fields: [],
  })
})

it('preserves previously normalized errors and handles unknown values', () => {
  const apiError = new ApiRequestError({ code: 'FORBIDDEN', message: 'Нет доступа' })
  expect(normalizeApiError(apiError)).toBe(apiError)
  expect(normalizeApiError(null)).toMatchObject({ code: 'UNKNOWN_ERROR' })
})

it('preserves HTTP status when the proxy returns an error outside the API envelope', () => {
  const config = { headers: new AxiosHeaders() }
  const error = new AxiosError('Bad Gateway', undefined, config, undefined, {
    status: 502,
    statusText: 'Bad Gateway',
    headers: {},
    config,
    data: 'Bad Gateway',
  })

  expect(normalizeApiError(error)).toMatchObject({
    status: 502,
    code: 'HTTP_ERROR',
    message: 'Bad Gateway',
    fields: [],
  })
})
