import { useState } from 'react'
import type { FormEvent, ChangeEvent } from 'react'

import { useMutation, useQueryClient } from '@tanstack/react-query'

import { ImagePlus, X } from 'lucide-react'

import {
  profileApi,
  profileKeys,
  interestOptions,
  skillOptions,
  goalOptions,
} from '@/entities/profile'

import type { Profile, ProfileDraft } from '@/entities/profile'

import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'

import { TagEditor } from '@/shared/ui/tag-editor'

import { getProfileCompletion } from '@/entities/profile'
import { ProfileProgress } from './ProfileProgress'

import { discoveryKeys } from '@/entities/discovery'

type EditProfileFormProps = {
  profile: Profile
  onSaved: () => void
  mode?: 'edit' | 'onboarding'
}

function readPhoto(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()

    reader.onload = () => resolve(String(reader.result))

    reader.onerror = () => reject(new Error('Не удалось прочитать фотографию'))

    reader.readAsDataURL(file)
  })
}

export function EditProfileForm({ profile, onSaved, mode = 'edit' }: EditProfileFormProps) {
  const queryClient = useQueryClient()

  const [draft, setDraft] = useState<ProfileDraft>({
    bio: profile.bio,
    interests: profile.interests,
    skills: profile.skills,
    goals: profile.goals,
    photos: profile.photos,
    telegram: profile.telegram,
    github: profile.github,
  })

  const [photoError, setPhotoError] = useState('')
  const [isReadingPhotos, setIsReadingPhotos] = useState(false)

  const mutation = useMutation({
    mutationFn: (data: ProfileDraft) => profileApi.updateOwn(profile.role, data),

    onSuccess: async (updatedProfile) => {
      const queryKey = profileKeys.own(profile.role)

      await queryClient.cancelQueries({ queryKey })

      queryClient.setQueryData(queryKey, updatedProfile)

      await queryClient.invalidateQueries({
        queryKey: discoveryKeys.lists(),
      })

      onSaved()
    },
  })

  function update<K extends keyof ProfileDraft>(key: K, value: ProfileDraft[K]) {
    setDraft((previous) => ({
      ...previous,
      [key]: value,
    }))
  }

  const isOnboarding = mode === 'onboarding'

  const completion = getProfileCompletion(draft)

  const canSubmit = profile.role !== 'student' || completion.isComplete

  async function handlePhotos(event: ChangeEvent<HTMLInputElement>) {
    const files = Array.from(event.target.files ?? [])

    event.target.value = ''
    setPhotoError('')

    if (!files.length) return

    if (files.length + draft.photos.length > 3) {
      setPhotoError('Можно загрузить не более 3 фотографий')
      return
    }

    const allowedTypes = ['image/jpeg', 'image/png', 'image/webp']

    const invalid = files.some(
      (file) => !allowedTypes.includes(file.type) || file.size > 2 * 1024 * 1024,
    )

    if (invalid) {
      setPhotoError('JPEG, PNG или WebP, до 2 МБ')
      return
    }

    setIsReadingPhotos(true)

    try {
      const photos = await Promise.all(files.map(readPhoto))

      setDraft((previous) => ({
        ...previous,
        photos: [...previous.photos, ...photos],
      }))
    } catch {
      setPhotoError('Не удалось загрузить фотографии')
    } finally {
      setIsReadingPhotos(false)
    }
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()

    if (mutation.isPending || isReadingPhotos || !canSubmit) {
      return
    }

    mutation.mutate({
      ...draft,
      bio: draft.bio.trim(),
      telegram: draft.telegram.trim(),
      github: draft.github.trim(),
    })
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-5">
      {isOnboarding && <ProfileProgress fields={completion.fields} />}
      <div className="grid gap-5 lg:grid-cols-2 lg:items-start">
        {/* Основная информация */}
        <section className="space-y-5 bg-background lg:rounded-card lg:border lg:border-border lg:p-5">
          <div className="space-y-3">
            <h2 className="text-sm font-extrabold">Фотографии</h2>

            <div className="grid grid-cols-3 gap-2">
              {draft.photos.map((photo, index) => (
                <div key={index} className="relative aspect-square overflow-hidden rounded-button">
                  <img
                    src={photo}
                    alt={`Фото ${index + 1}`}
                    loading="eager"
                    decoding="async"
                    className="size-full object-cover"
                  />

                  <button
                    type="button"
                    aria-label={`Удалить фото ${index + 1}`}
                    onClick={() =>
                      update(
                        'photos',
                        draft.photos.filter((_, i) => i !== index),
                      )
                    }
                    className="absolute top-2 right-2 grid size-7 place-items-center rounded-full bg-black/50 text-white"
                  >
                    <X size={15} />
                  </button>
                </div>
              ))}

              {draft.photos.length < 3 && (
                <label className="flex aspect-square cursor-pointer flex-col items-center justify-center gap-2 rounded-button border border-dashed border-input-border bg-surface text-primary focus-within:ring-2 focus-within:ring-primary">
                  <ImagePlus size={26} />

                  <span className="text-center text-xs font-medium">Добавить фото</span>

                  <input
                    type="file"
                    multiple
                    accept="image/jpeg,image/png,image/webp"
                    aria-label="Добавить фотографии"
                    disabled={isReadingPhotos}
                    onChange={(event) => void handlePhotos(event)}
                    className="sr-only"
                  />
                </label>
              )}
            </div>

            <p className="text-xs text-muted">{draft.photos.length}/3 фотографии</p>

            {photoError && (
              <p role="alert" className="text-xs text-error">
                {photoError}
              </p>
            )}
          </div>

          <div className="space-y-2">
            <label htmlFor="profile-bio" className="text-sm font-extrabold">
              О себе
            </label>

            <textarea
              id="profile-bio"
              value={draft.bio}
              maxLength={420}
              rows={5}
              placeholder="Расскажи о себе"
              onChange={(event) => update('bio', event.target.value)}
              className="w-full resize-y rounded-button border border-input-border bg-surface p-3 text-base outline-none focus:border-primary"
            />

            <p className="text-right text-xs text-muted">{draft.bio.length}/420</p>
          </div>

          <Input
            label="Telegram"
            value={draft.telegram}
            placeholder="@username"
            onChange={(event) => update('telegram', event.target.value)}
          />

          <Input
            label="GitHub или портфолио"
            value={draft.github}
            placeholder="https://github.com/username"
            onChange={(event) => update('github', event.target.value)}
          />

          <p className="text-xs leading-relaxed text-muted">
            Имя, институт, курс и группа подтягиваются из университетской учётной записи.
          </p>
        </section>

        {/* Интересы и навыки */}
        <section className="space-y-6 bg-background lg:rounded-card lg:border lg:border-border lg:p-5">
          <TagEditor
            title="Интересы"
            options={interestOptions}
            value={draft.interests}
            onChange={(value) => update('interests', value)}
          />

          <TagEditor
            title="Hard skills"
            options={skillOptions}
            value={draft.skills}
            onChange={(value) => update('skills', value)}
          />

          <TagEditor
            title="Цели"
            options={goalOptions}
            value={draft.goals}
            allowCustom={false}
            onChange={(value) => update('goals', value)}
          />
        </section>
      </div>

      {mutation.isError && (
        <p role="alert" className="rounded-button bg-error-background p-3 text-sm text-error">
          {mutation.error.message}
        </p>
      )}

      <div className="space-y-3 border-t border-border pt-4">
        {!canSubmit && (
          <p className="text-sm text-muted">
            Добавьте фотографию, описание, интересы и hard skills.
          </p>
        )}

        <Button
          type="submit"
          size="lg"
          disabled={!canSubmit || mutation.isPending || isReadingPhotos}
          className="w-full md:w-auto md:min-w-48"
        >
          {isReadingPhotos
            ? 'Загрузка фотографий...'
            : mutation.isPending
              ? 'Сохранение...'
              : isOnboarding
                ? 'Завершить заполнение'
                : 'Сохранить изменения'}
        </Button>
      </div>
    </form>
  )
}
