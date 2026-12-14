import { useRef, useState } from 'react'

import type { FormEvent } from 'react'

import { Link } from 'react-router'

import { useCatalog } from '@/entities/catalog'
import type { Role } from '@/entities/session'
import { Switch } from '@/shared/ui/switch'

import { EventCover, getTodayKey } from '@/entities/event'

import type { EventDetail } from '@/entities/event'
import { getProfileSession } from '@/entities/profile'
import { normalizeApiError } from '@/shared/api'

import { getCreateAttempt, getEventPatch, validateEventDraft } from '../model/event-draft'
import type { EventDraft } from '../model/event-draft'

import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'
import { Card } from '@/shared/ui/card'

import { useSaveEvent } from '../model/useSaveEvent'

type EventFormProps = {
  role?: Role
  accountId?: string
  event?: EventDetail

  onSaved: (event: EventDetail) => void
}

export function EventForm({ role, accountId, event, onSaved }: EventFormProps) {
  const isEdit = Boolean(event)

  const [draft, setDraft] = useState<EventDraft>({
    title: event?.title ?? '',
    description: event?.description ?? '',
    date: event?.date ?? getTodayKey(),
    isTag: event?.isTag ?? false,
    tagIds: event?.tags?.map(({ id }) => id) ?? [],
  })

  const [submitted, setSubmitted] = useState(false)
  const [original] = useState(event)
  const attempt = useRef<ReturnType<typeof getCreateAttempt>>(undefined)
  const submitting = useRef(false)
  const save = useSaveEvent(role, accountId)

  const tags = useCatalog(accountId ?? role ?? 'event', { kind: 'tags' }, '', role)

  const payload = {
    ...draft,
    title: draft.title.trim(),
    description: draft.description.trim(),
    date: draft.date,
  }
  const patch = original ? getEventPatch(payload, original) : undefined
  const unchanged = patch && Object.keys(patch).length === 0
  const validation = validateEventDraft(patch ?? payload)
  const error = save.error ? normalizeApiError(save.error) : undefined

  function changeField(field: 'title' | 'description' | 'date', value: string) {
    if (save.isError) save.reset()
    setDraft((previous) => ({ ...previous, [field]: value }))
  }

  function fieldError(field: keyof EventDraft) {
    return (
      (submitted ? validation[field] : undefined) ??
      error?.fields.find((entry) => entry.field === field)?.message
    )
  }

  async function handleSubmit(submitEvent: FormEvent<HTMLFormElement>) {
    submitEvent.preventDefault()
    if (submitting.current || unchanged) return
    setSubmitted(true)
    if (Object.keys(validation).length) return

    const session = getProfileSession(accountId ?? '', role)
    if (!session) return
    const { signal } = session

    submitting.current = true
    try {
      const options = {
        onSuccess: (saved: EventDetail) => {
          if (!signal?.aborted) onSaved(saved)
        },
      }
      if (original && patch) {
        await save.mutateAsync({ input: { eventId: original.eventId, patch }, signal }, options)
      } else {
        attempt.current = getCreateAttempt(payload, attempt.current)
        await save.mutateAsync(
          { input: { create: payload, key: attempt.current.key }, signal },
          options,
        )
      }
    } catch {
      // The mutation exposes the error and the form keeps its draft and create key.
    } finally {
      submitting.current = false
    }
  }

  return (
    <form onSubmit={(event) => void handleSubmit(event)} noValidate className="space-y-5">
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
            error={fieldError('title')}
            required
            disabled={save.isPending}
            onChange={(event) => changeField('title', event.target.value)}
          />

          <p className="text-right text-xs text-muted">{[...draft.title].length}/120</p>
        </div>

        <Input
          label="Дата мероприятия"
          type="date"
          min={getTodayKey()}
          error={fieldError('date')}
          className="max-w-full min-w-0"
          value={draft.date}
          required
          disabled={save.isPending}
          onChange={(event) => changeField('date', event.target.value)}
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
            aria-invalid={Boolean(fieldError('description'))}
            aria-describedby={fieldError('description') ? 'event-description-error' : undefined}
            rows={7}
            disabled={save.isPending}
            onChange={(event) => changeField('description', event.target.value)}
            className="w-full resize-y rounded-button border border-input-border bg-background p-3 text-sm text-foreground outline-none placeholder:text-muted focus:border-primary focus:ring-2 focus:ring-primary/20"
          />

          {fieldError('description') && (
            <p id="event-description-error" className="text-xs text-error">
              {fieldError('description')}
            </p>
          )}
          <p className="text-right text-xs text-muted">{[...draft.description].length}/1500</p>
        </div>

        <div className="space-y-3">
          {role && (
            <div className="flex items-center justify-between gap-2">
              <span className="text-sm font-bold">Создать тег мероприятия</span>
              <Switch
                label="Создать тег мероприятия"
                checked={draft.isTag}
                disabled={save.isPending}
                onChange={(isTag) => setDraft((current) => ({ ...current, isTag }))}
              />
            </div>
          )}
          <fieldset className="space-y-2" disabled={save.isPending}>
            <legend className="text-sm font-bold">Связанные теги</legend>
            <div className="flex flex-wrap gap-2">
              {[
                ...new Map(
                  [
                    ...(event?.tags ?? []),
                    ...(tags.data?.pages.flatMap((page) => page.items) ?? []),
                  ].map((tag) => [tag.id, tag]),
                ).values(),
              ].map((tag) => {
                const selected = draft.tagIds?.includes(tag.id) ?? false
                return (
                  <Button
                    key={tag.id}
                    size="sm"
                    variant={selected ? 'secondary' : 'ghost'}
                    aria-pressed={selected}
                    disabled={!selected && (draft.tagIds?.length ?? 0) >= 10}
                    onClick={() =>
                      setDraft((current) => ({
                        ...current,
                        tagIds: selected
                          ? current.tagIds?.filter((id) => id !== tag.id)
                          : [...(current.tagIds ?? []), tag.id],
                      }))
                    }
                  >
                    {tag.title}
                  </Button>
                )
              })}
            </div>
            {tags.hasNextPage && (
              <Button size="sm" onClick={() => void tags.fetchNextPage()}>
                Ещё теги
              </Button>
            )}
            {tags.isError && (
              <Button size="sm" onClick={() => void tags.refetch()}>
                Повторить загрузку тегов
              </Button>
            )}
          </fieldset>
        </div>

        {error && (
          <p role="alert" className="rounded-button bg-error-background p-3 text-sm text-error">
            {error.fields.some(({ field }) => field === 'organizer.displayName') ? (
              <>
                Заполните имя организатора в{' '}
                <Link to="/profile/edit" className="underline">
                  профиле
                </Link>{' '}
                и вернитесь к созданию.
              </>
            ) : error.status === 401 ? (
              'Повторите сохранение после восстановления сессии.'
            ) : (
              error.message
            )}
          </p>
        )}
      </Card>

      <Button
        type="submit"
        className="w-full"
        disabled={Boolean(unchanged)}
        loading={save.isPending}
      >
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
