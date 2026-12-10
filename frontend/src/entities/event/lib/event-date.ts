export function getTodayKey(): string {
  return new Intl.DateTimeFormat('sv-SE', {
    timeZone: 'Europe/Moscow',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(new Date())
}

export function formatEventDate(date: string): string {
  return new Intl.DateTimeFormat('ru-RU', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
    timeZone: 'UTC',
  }).format(new Date(`${date}T00:00:00Z`))
}

export function formatEventMonth(month: string): string {
  return new Intl.DateTimeFormat('ru-RU', {
    month: 'long',
    year: 'numeric',
    timeZone: 'UTC',
  }).format(new Date(`${month}-01T00:00:00Z`))
}

export function shiftMonth(month: string, offset: number): string {
  const date = new Date(`${month}-01T00:00:00Z`)

  date.setUTCMonth(date.getUTCMonth() + offset)

  return date.toISOString().slice(0, 7)
}

export function getMonthDays(month: string) {
  const first = new Date(`${month}-01T00:00:00Z`)

  const offset = (first.getUTCDay() + 6) % 7

  const last = new Date(first)

  last.setUTCMonth(last.getUTCMonth() + 1, 0)

  const days = Array.from({ length: last.getUTCDate() }, (_, index) => {
    const day = index + 1

    return {
      day,
      date: `${month}-${String(day).padStart(2, '0')}`,
    }
  })

  return {
    offset,
    days,
  }
}
