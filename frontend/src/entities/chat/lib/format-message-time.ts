export function formatMessageTime(timestamp: string): string {
  const date = new Date(timestamp)
  const now = new Date()

  if (Number.isNaN(date.getTime())) {
    return ''
  }

  const isToday = date.toDateString() === now.toDateString()

  if (isToday) {
    return new Intl.DateTimeFormat('ru-RU', {
      hour: '2-digit',
      minute: '2-digit',
    }).format(date)
  }

  return new Intl.DateTimeFormat('ru-RU', {
    day: 'numeric',
    month: 'short',
    ...(date.getFullYear() !== now.getFullYear() ? { year: 'numeric' } : {}),
  }).format(date)
}
