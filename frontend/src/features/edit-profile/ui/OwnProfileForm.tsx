import { useId, useRef, useState } from 'react'
import type { FormEvent } from 'react'

import { getProfileCompletion, getProfileSession, useSaveOwnProfile } from '@/entities/profile'
import type { OwnProfile } from '@/entities/profile'
import { syncSessionAccount, useSessionStore } from '@/entities/session'
import type { Role } from '@/entities/session'
import { useCatalogTitles } from '@/entities/catalog'
import { ProfileMediaEditor } from '@/features/edit-avatar'
import { normalizeApiError } from '@/shared/api'
import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'
import {
  profileBioLimit,
  universityFields,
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
  demoRole,
}: {
  profile: OwnProfile
  userId: string
  onboarding: boolean
  onSaved: () => void
  demoRole?: Role
}) {
  const genderId = useId()
  const [baseline, setBaseline] = useState(profile)
  const [values, setValues] = useState(() => toForm(profile))
  const [errors, setErrors] = useState<ProfileFormErrors>({})
  const [feedback, setFeedback] = useState('')
  const [syncNeeded, setSyncNeeded] = useState(false)
  const [busy, setBusy] = useState(false)
  const [creating, setCreating] = useState({ INTEREST: false, SKILL: false, goals: false })
  const locked = useRef(false)
  const validation = validateProfile(values)
  const mutation = useSaveOwnProfile(userId, demoRole)
  const loggingOut = useSessionStore((state) => state.loggingOut)
  const accountRole = useSessionStore((state) => state.account?.role)
  const canCreate = demoRole ? demoRole === 'admin' : accountRole === 'ADMIN'
  const selected = useCatalogTitles(userId, 'tags', values.tagIds, demoRole)
  const tags = (selected.data ?? []).filter((term) => 'type' in term)
  const { fields: progress, isComplete: complete } = getProfileCompletion({
    photos: profile.photos ?? [],
    bio: validation.bio ? '' : values.bio,
    gender: demoRole ? values.gender : undefined,
    tags,
  })
  const disabled = busy || loggingOut || Object.values(creating).some(Boolean)
  const needsComplete = onboarding || (demoRole === 'student' && baseline.state === 'COMPLETE')

  async function verify(signal: AbortSignal) {
    try {
      const account = await syncSessionAccount(signal)
      setSyncNeeded(false)
      if (!onboarding || account.profileState === 'COMPLETE') onSaved()
      else
        setFeedback(
          'Анкета сохранена. Сервер считает её незаполненной. Проверьте фото, описание, интересы и навыки.',
        )
    } catch {
      if (signal.aborted) return
      setSyncNeeded(true)
      setFeedback('Анкета сохранена. Не удалось проверить её состояние. Повторите проверку сессии.')
    }
  }

  async function retryCheck() {
    const session = getProfileSession(userId, demoRole)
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
    if (disabled || locked.current || syncNeeded || (needsComplete && !complete)) return
    setFeedback('')
    setErrors(validation)
    const firstInvalid = Object.keys(validation)[0]
    if (firstInvalid) {
      const field = event.currentTarget.elements.namedItem(firstInvalid)
      if (field instanceof HTMLElement) field.focus()
      return
    }

    const needsReplace =
      baseline.state === 'INCOMPLETE' &&
      (demoRole ? !baseline.gender && Boolean(values.gender) : !baseline.tagIds?.length)
    const replace = needsReplace ? toReplace(values) : undefined
    const patch = toPatch(values, baseline)
    if (!replace && !Object.keys(patch).length) {
      if (onboarding && !demoRole) await retryCheck()
      else onSaved()
      return
    }

    locked.current = true
    setBusy(true)
    try {
      const result = await mutation.mutateAsync(
        replace
          ? { replace: { ...replace, interestedEventIds: baseline.interestedEventIds } }
          : { patch },
      )
      setBaseline(result.profile)
      setValues(toForm(result.profile))
      if (demoRole) {
        if (!onboarding || result.profile.state === 'COMPLETE') onSaved()
        else setFeedback('Проверьте обязательные поля анкеты.')
      } else await verify(result.signal)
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

  return (
    <form noValidate onSubmit={(event) => void submit(event)} className="space-y-5">
      {onboarding && <ProfileProgress fields={progress} />}
      <fieldset disabled={busy || loggingOut || syncNeeded} className="min-w-0">
        <div
          className={onboarding || demoRole ? 'grid items-start gap-5 lg:grid-cols-2' : 'space-y-5'}
        >
          <section
            className="min-w-0 space-y-5 rounded-card border border-border bg-background p-4 md:p-5"
            aria-labelledby="own-profile-personal"
          >
            <h2 id="own-profile-personal" className="text-lg font-extrabold lg:text-section">
              Основная информация
            </h2>
            <div className="grid gap-4 sm:grid-cols-2">
              {universityFields.map(({ name, label }) => (
                <Input
                  key={name}
                  name={name}
                  label={label}
                  value={profile[name]?.toString() ?? ''}
                  readOnly
                />
              ))}
              {demoRole && (
                <div className="flex flex-col gap-1.5 text-sm font-semibold">
                  <label htmlFor={genderId}>Пол</label>
                  <select
                    id={genderId}
                    name="gender"
                    value={values.gender}
                    className="min-w-0 rounded-button border border-input-border bg-background p-3 text-field font-normal"
                    onChange={(event) => {
                      const gender = event.target.value
                      if (gender === '' || gender === 'MALE' || gender === 'FEMALE')
                        setValues({ ...values, gender })
                    }}
                  >
                    <option value="">Не выбран</option>
                    <option value="MALE">Мужской</option>
                    <option value="FEMALE">Женский</option>
                  </select>
                </div>
              )}
            </div>
            <ProfileMediaEditor
              profile={profile}
              demoRole={demoRole}
              legacyAvatar={!onboarding && !demoRole}
            />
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
            <Input
              name="telegram"
              label="Telegram"
              value={values.telegram}
              error={errors.telegram}
              onChange={(event) => setValues({ ...values, telegram: event.target.value })}
            />
            <Input
              name="portfolioUrl"
              label="Портфолио"
              value={values.portfolioUrl}
              error={errors.portfolioUrl}
              onChange={(event) => setValues({ ...values, portfolioUrl: event.target.value })}
            />
          </section>
          <section
            className="min-w-0 space-y-4 rounded-card border border-border bg-background p-4 md:p-5"
            aria-labelledby="own-profile-catalog"
          >
            <h2 id="own-profile-catalog" className="text-lg font-extrabold lg:text-section">
              Теги и цели
            </h2>
            <div className={onboarding ? 'grid gap-5' : 'grid gap-5 sm:grid-cols-2'}>
              {(
                [
                  { type: 'INTEREST', label: 'Интересы' },
                  { type: 'SKILL', label: 'Hard skills' },
                ] as const
              ).map(({ type, label }) => {
                const ids = tags.flatMap((tag) => (tag.type === type ? [tag.id] : []))
                return (
                  <CatalogPicker
                    key={type}
                    userId={userId}
                    kind="tags"
                    type={type}
                    label={label}
                    limit={10}
                    maxTotalReached={values.tagIds.length >= 10}
                    ids={ids}
                    initialIds={ids}
                    error={errors.tagIds}
                    canCreate={canCreate}
                    demoRole={demoRole}
                    onChange={(next) =>
                      setValues((draft) => ({
                        ...draft,
                        tagIds: [
                          ...draft.tagIds.filter((id) => !ids.includes(id)),
                          ...next.filter((id) => !draft.tagIds.includes(id) || ids.includes(id)),
                        ],
                      }))
                    }
                    onCreating={(pending) =>
                      setCreating((current) => ({ ...current, [type]: pending }))
                    }
                  />
                )
              })}
              <CatalogPicker
                userId={userId}
                kind="goals"
                canCreate={canCreate}
                demoRole={demoRole}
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
          disabled={disabled || (needsComplete && !complete)}
          className={onboarding ? 'w-full sm:w-auto' : undefined}
        >
          {onboarding
            ? 'Завершить заполнение'
            : demoRole
              ? 'Сохранить изменения'
              : 'Сохранить анкету'}
        </Button>
      )}
    </form>
  )
}
