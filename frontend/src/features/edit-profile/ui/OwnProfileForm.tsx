import { useRef, useState } from 'react'
import type { FormEvent } from 'react'

import { useSaveOwnProfile } from '@/entities/profile'
import type { OwnProfile } from '@/entities/profile'
import { realSessionRecovery, syncSessionAccount, useSessionStore } from '@/entities/session'
import { normalizeApiError } from '@/shared/api'
import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'
import {
  getRequiredProfileFields,
  profileBioLimit,
  textFields,
  toForm,
  toPatch,
  toReplace,
  validateProfile,
} from '../model/own-profile-form'
import type { ProfileFormErrors } from '../model/own-profile-form'
import { ProfileProgress } from './ProfileProgress'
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
  const validation = validateProfile(values)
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
      {onboarding && <ProfileProgress fields={getRequiredProfileFields(validation)} />}
      <fieldset disabled={busy || loggingOut || syncNeeded} className="min-w-0">
        <div className={onboarding ? 'grid items-start gap-5 lg:grid-cols-2' : 'space-y-5'}>
          <section
            className="min-w-0 space-y-5 rounded-card border border-border bg-background p-4 md:p-5"
            aria-labelledby="own-profile-personal"
          >
            <h2 id="own-profile-personal" className="text-lg font-extrabold lg:text-section">
              Основная информация
            </h2>
            <div className="grid gap-4 sm:grid-cols-2">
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
            </div>
            <div className="flex flex-col gap-1.5 text-sm font-semibold">
              <label htmlFor="own-profile-bio">О себе</label>
              <textarea
                id="own-profile-bio"
                name="bio"
                rows={4}
                value={values.bio}
                aria-invalid={Boolean(errors.bio)}
                aria-describedby={errors.bio ? 'bio-count bio-error' : 'bio-count'}
                placeholder="Например, чем увлекаешься и с кем хочешь познакомиться"
                onChange={(event) => setValues({ ...values, bio: event.target.value })}
                className="min-w-0 resize-y rounded-button border border-input-border bg-background p-3 text-field font-normal"
              />
              <span id="bio-count" className="text-right text-xs font-normal text-secondary">
                {[...values.bio].length} / {profileBioLimit}
              </span>
              {errors.bio && (
                <span id="bio-error" className="text-xs text-error">
                  {errors.bio}
                </span>
              )}
            </div>
          </section>
          <section
            className="min-w-0 space-y-4 rounded-card border border-border bg-background p-4 md:p-5"
            aria-labelledby="own-profile-catalog"
          >
            <h2 id="own-profile-catalog" className="text-lg font-extrabold lg:text-section">
              Теги и цели
            </h2>
            <div className={onboarding ? 'grid gap-5' : 'grid gap-5 sm:grid-cols-2'}>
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
          </section>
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
        <Button
          type="submit"
          size={onboarding ? 'lg' : 'md'}
          loading={busy}
          disabled={disabled}
          className={onboarding ? 'w-full sm:w-auto' : undefined}
        >
          {onboarding ? 'Завершить заполнение' : 'Сохранить анкету'}
        </Button>
      )}
    </form>
  )
}
