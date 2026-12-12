import axios from 'axios'

import type { components } from './generated/schema'

type ErrorField = components['schemas']['ErrorField']

type ApiErrorResponse = components['schemas']['ApiError']

type ApiErrorDetails = {
  status?: number
  code: string
  message: string
  retryAfter?: string
  requestId?: string
  fields?: ErrorField[]
}

export class ApiRequestError extends Error {
  readonly status?: number
  readonly code: string
  readonly retryAfter?: string
  readonly requestId?: string
  readonly fields: ErrorField[]

  constructor(details: ApiErrorDetails) {
    super(details.message)

    this.name = 'ApiRequestError'
    this.status = details.status
    this.code = details.code
    this.retryAfter = details.retryAfter
    this.requestId = details.requestId
    this.fields = details.fields ?? []
  }
}

export function normalizeApiError(error: unknown): ApiRequestError {
  if (error instanceof ApiRequestError) {
    return error
  }

  if (axios.isAxiosError<ApiErrorResponse>(error)) {
    const status = error.response?.status
    const retryAfter = error.response?.headers?.['retry-after']
    const details = error.response?.data?.error

    return new ApiRequestError({
      status,
      retryAfter: typeof retryAfter === 'string' ? retryAfter : undefined,
      code: details?.code ?? (status ? 'HTTP_ERROR' : 'NETWORK_ERROR'),
      message: details?.message ?? error.message,
      requestId: details?.requestId,
      fields: details?.fields,
    })
  }

  return new ApiRequestError({
    code: 'UNKNOWN_ERROR',
    message: error instanceof Error ? error.message : 'Неизвестная ошибка',
  })
}
