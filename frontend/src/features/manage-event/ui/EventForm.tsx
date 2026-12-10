import { useState } from 'react'

import type { FormEvent } from 'react'

import { EventCover, getTodayKey } from '@/entities/event'

import type { EventCreate, EventDetail } from '@/entities/event'

import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'
import { Card } from '@/shared/ui/card'

import { useSaveEvent } from '../model/useSaveEvent'

type EventFormProps = {
  role: string
  event?: EventDetail

  onSaved: (event: EventDetail) => void
}

export function EventForm({ role, event, onSaved }: EventFormProps) {
  const isEdit = Boolean(event)

  const [draft, setDraft] = useState<EventCreate>({
    title: event?.title ?? '',
    description: event?.description ?? '',
    date: event?.date ?? getTodayKey(),
  })

  const save = useSaveEvent(role, event?.eventId)

  const canSubmit =
    draft.title.trim().length > 0 &&
    draft.title.length <= 120 &&
    draft.description.trim().length > 0 &&
    draft.description.length <= 1500 &&
    Boolean(draft.date) &&
    draft.date >= getTodayKey()

  function handleSubmit(submitEvent: FormEvent<HTMLFormElement>) {
    submitEvent.preventDefault()

    if (!canSubmit || save.isPending) return

    save.mutate(
      {
        title: draft.title.trim(),

        description: draft.description.trim(),

        date: draft.date,
      },
      {
        onSuccess: onSaved,
      },
    )
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-5">
      <EventCover
        className="h-32 rounded-card"
        label={isEdit ? 'Редактирование мероприятия' : 'Новое мероприятие'}
      />

      <Card className="space-y-5">
        <div className="space-y-1">
          <Input
            label="Название мероприятия"
            placeholder="Например, Хакатон МИРЭА"
            value={draft.title}
            maxLength={120}
            required
            disabled={save.isPending}
            onChange={(event) =>
              setDraft((previous) => ({
                ...previous,
                title: event.target.value,
              }))
            }
          />

          <p className="text-right text-xs text-muted">{draft.title.length}/120</p>
        </div>

        <Input
          label="Дата мероприятия"
          type="date"
          min={getTodayKey()}
          value={draft.date}
          required
          disabled={save.isPending}
          onChange={(event) =>
            setDraft((previous) => ({
              ...previous,
              date: event.target.value,
            }))
          }
        />

        <div className="space-y-2">
          <label htmlFor="event-description" className="text-sm font-bold text-foreground">
            Описание
          </label>

          <textarea
            id="event-description"
            value={draft.description}
            placeholder="Расскажи о мероприятии..."
            required
            maxLength={1500}
            rows={7}
            disabled={save.isPending}
            onChange={(event) =>
              setDraft((previous) => ({
                ...previous,

                description: event.target.value,
              }))
            }
            className="w-full resize-y rounded-button border border-input-border bg-background p-3 text-sm text-foreground outline-none placeholder:text-muted focus:border-primary focus:ring-2 focus:ring-primary/20"
          />

          <p className="text-right text-xs text-muted">{draft.description.length}/1500</p>
        </div>

        {save.isError && (
          <p role="alert" className="rounded-button bg-error-background p-3 text-sm text-error">
            {save.error.message}
          </p>
        )}
      </Card>

      <Button type="submit" className="w-full" disabled={!canSubmit} loading={save.isPending}>
        {isEdit ? 'Сохранить изменения' : 'Опубликовать мероприятие'}
      </Button>

      {!isEdit && (
        <p className="text-center text-xs text-muted">
          После публикации мероприятие появится в общем каталоге.
        </p>
      )}
    </form>
  )
}
