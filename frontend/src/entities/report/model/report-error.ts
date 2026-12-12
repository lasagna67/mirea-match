import { normalizeApiError } from '@/shared/api'

export function getReportErrorMessage(error: unknown, action: 'read' | 'create' | 'update') {
  const { status, retryAfter } = normalizeApiError(error)
  switch (status) {
    case 400:
    case 422:
      return 'Сервер отклонил запрос. Проверьте данные и повторите попытку.'
    case 401:
      return 'Повторите действие вручную после обновления сессии.'
    case 403:
      return 'Доступ запрещён или проверка безопасности запроса не пройдена.'
    case 404:
      return action === 'create' ? 'Пользователь не найден.' : 'Жалоба не найдена.'
    case 409:
      return 'Статус жалобы изменился. Проверьте актуальные данные перед повторным действием.'
    case 429: {
      const now = Date.now()
      const delay =
        retryAfter &&
        (/^\d+$/.test(retryAfter)
          ? Number(retryAfter)
          : Math.ceil((Date.parse(retryAfter) - now) / 1000))
      return typeof delay === 'number' && Number.isFinite(delay) && delay > 0
        ? `Лимит жалоб исчерпан. Повторите попытку через ${Math.ceil(delay / 60)} мин.`
        : 'Лимит жалоб исчерпан. Повторите попытку позже.'
    }
    default:
      if (action === 'create' && (status === undefined || status >= 500)) {
        return 'Не удалось подтвердить отправку. Жалоба могла быть принята. Повторная отправка может создать дубликат.'
      }
      return 'Сервис модерации временно недоступен. Повторите попытку позже.'
  }
}
