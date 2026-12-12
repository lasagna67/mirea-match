import { useRef, useState } from 'react'
import type { FormEvent } from 'react'

import { useSaveOwnProfile } from '@/entities/profile'
import type { OwnProfile } from '@/entities/profile'
import { realSessionRecovery, syncSessionAccount, useSessionStore } from '@/entities/session'
import { normalizeApiError } from '@/shared/api'
import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'
import { textFields, toForm, toPatch, toReplace, validateProfile } from '../model/own-profile-form'
import type { ProfileFormErrors } from '../model/own-profile-form'
import { CatalogPicker } from './CatalogPicker'

export function OwnProfileForm({
  profile,
  userId,
  onboarding,
  onSaved,
}: {
  profile: OwnProfile
  userId: string
  onboarding: boolean
  onSaved: () => void
}) {
  const [baseline, setBaseline] = useState(profile)
  const [values, setValues] = useState(() => toForm(profile))
  const [errors, setErrors] = useState<ProfileFormErrors>({})
  const [feedback, setFeedback] = useState('')
  const [syncNeeded, setSyncNeeded] = useState(false)
  const [busy, setBusy] = useState(false)
  const [creating, setCreating] = useState({ tags: false, goals: false })
  const locked = useRef(false)
  const mutation = useSaveOwnProfile(userId)
  const loggingOut = useSessionStore((state) => state.loggingOut)
  const disabled = busy || loggingOut || creating.tags || creating.goals

  async function verify(signal: AbortSignal) {
    try {
      const account = await syncSessionAccount(signal)
      setSyncNeeded(false)
      if (account.profileState === 'COMPLETE') onSaved()
      else
        setFeedback(
          'Анкета сохранена. Сервер считает её незаполненной. Проверьте имя, фамилию, институт, курс и учебную группу.',
        )
    } catch {
      if (signal.aborted) return
      setSyncNeeded(true)
      setFeedback('Анкета сохранена. Не удалось проверить её состояние. Повторите проверку сессии.')
    }
  }

  async function retryCheck() {
    const session = realSessionRecovery.current()
    if (!session || locked.current) return
    locked.current = true
    setBusy(true)
    try {
      await verify(session.signal)
    } finally {
      locked.current = false
      setBusy(false)
    }
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (disabled || locked.current || syncNeeded) return
    setFeedback('')
    const validation = validateProfile(values)
    setErrors(validation)
    const firstInvalid = Object.keys(validation)[0]
    if (firstInvalid) {
      const field = event.currentTarget.elements.namedItem(firstInvalid)
      if (field instanceof HTMLElement) field.focus()
      return
    }

    const replace = baseline.state === 'INCOMPLETE' && !baseline.firstName && !baseline.lastName
    const patch = toPatch(values, baseline)
    if (!replace && !Object.keys(patch).length) {
      if (onboarding)
        setFeedback('Сервер считает анкету незаполненной. Проверьте обязательные поля.')
      else onSaved()
      return
    }

    locked.current = true
    setBusy(true)
    try {
      const result = await mutation.mutateAsync(
        replace
          ? { replace: { ...toReplace(values), interestedEventIds: baseline.interestedEventIds } }
          : { patch },
      )
      setBaseline(result.profile)
      setValues(toForm(result.profile))
      await verify(result.signal)
    } catch (error) {
      const failure = normalizeApiError(error)
      setErrors(
        Object.fromEntries(
          failure.fields.map(({ field, message, code }) => [field, message || code]),
        ),
      )
      setFeedback(
        failure.status === 401 ? 'Повторите сохранение после обновления сессии.' : failure.message,
      )
    } finally {
      locked.current = false
      setBusy(false)
    }
  }

  const managed = baseline.universityManagedFields ?? []

  return (
    <form noValidate onSubmit={(event) => void submit(event)} className="space-y-5">
      <fieldset disabled={busy || loggingOut || syncNeeded} className="min-w-0 space-y-5">
        <div className="grid gap-4 rounded-card border border-border bg-background p-4 sm:grid-cols-2">
          {textFields
            .filter(({ name }) => name !== 'bio')
            .map(({ name, label, required }) => (
              <Input
                key={name}
                name={name}
                label={label}
                required={required}
                error={errors[name]}
                value={values[name]}
                readOnly={managed.some((field) => field === name)}
                onChange={(event) => setValues({ ...values, [name]: event.target.value })}
              />
            ))}
          <Input
            name="course"
            label="Курс"
            type="number"
            min={1}
            max={6}
            required
            error={errors.course}
            value={values.course}
            readOnly={managed.includes('course')}
            onChange={(event) => setValues({ ...values, course: event.target.value })}
          />
          <label className="flex flex-col gap-1.5 text-sm font-semibold sm:col-span-2">
            О себе
            <textarea
              name="bio"
              rows={4}
              value={values.bio}
              aria-invalid={Boolean(errors.bio)}
              aria-describedby={errors.bio ? 'bio-error' : undefined}
              onChange={(event) => setValues({ ...values, bio: event.target.value })}
              className="rounded-button border border-input-border bg-background p-3"
            />
            {errors.bio && (
              <span id="bio-error" className="text-xs text-error">
                {errors.bio}
              </span>
            )}
          </label>
        </div>
        <div className="grid gap-4 rounded-card border border-border bg-background p-4 sm:grid-cols-2">
          <CatalogPicker
            userId={userId}
            kind="tags"
            label="Теги"
            limit={10}
            ids={values.tagIds}
            initialIds={baseline.tagIds ?? []}
            error={errors.tagIds}
            onChange={(tagIds) => setValues((draft) => ({ ...draft, tagIds }))}
            onCreating={(tags) => setCreating((pending) => ({ ...pending, tags }))}
          />
          <CatalogPicker
            userId={userId}
            kind="goals"
            label="Цели"
            limit={3}
            ids={values.goalIds}
            initialIds={baseline.goalIds ?? []}
            error={errors.goalIds}
            onChange={(goalIds) => setValues((draft) => ({ ...draft, goalIds }))}
            onCreating={(goals) => setCreating((pending) => ({ ...pending, goals }))}
          />
        </div>
      </fieldset>
      {feedback && (
        <p role="alert" className="text-sm text-secondary">
          {feedback}
        </p>
      )}
      {syncNeeded ? (
        <Button loading={busy} disabled={loggingOut} onClick={() => void retryCheck()}>
          Проверить сессию
        </Button>
      ) : (
        <Button type="submit" loading={busy} disabled={disabled}>
          Сохранить анкету
        </Button>
      )}
    </form>
  )
}
