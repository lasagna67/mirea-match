import { useEffect, useId, useState } from 'react'

import { Avatar } from '@/shared/ui/avatar'
import { Button } from '@/shared/ui/button'

import { avatarMimeTypes, validateAvatarFile } from '../model/avatar-file'
import { useAvatarEdit } from '../model/use-avatar-edit'

const stages = {
  link: 'Получаем ссылку…',
  upload: 'Загружаем фотографию…',
  confirm: 'Подтверждаем загрузку…',
  remove: 'Удаляем фотографию…',
  refresh: 'Обновляем профиль…',
}

export function AvatarEditor({
  userId,
  name,
  avatarUrl,
  showCurrent = true,
}: {
  userId: string
  name: string
  avatarUrl?: string | null
  showCurrent?: boolean
}) {
  const inputId = useId()
  const [preview, setPreview] = useState<{ file: File; url: string }>()
  const [validation, setValidation] = useState<string>()
  const [confirmRemoval, setConfirmRemoval] = useState(false)
  const edit = useAvatarEdit(userId, () => setPreview(undefined))
  const busy = edit.stage !== undefined
  const previewUrl = preview?.url

  useEffect(() => {
    if (previewUrl) return () => URL.revokeObjectURL(previewUrl)
  }, [previewUrl])

  return (
    <section aria-label="Фотография профиля" className="space-y-3">
      {showCurrent && <Avatar name={name} src={avatarUrl} size="xl" />}
      <div className="flex flex-wrap items-center gap-2">
        <label htmlFor={inputId} className="text-sm font-bold">
          {avatarUrl ? 'Заменить фотографию' : 'Выбрать фотографию'}
        </label>
        <input
          id={inputId}
          type="file"
          accept={avatarMimeTypes.join(',')}
          disabled={busy || confirmRemoval || edit.retry === 'refresh'}
          className="max-w-full text-sm file:mr-2 file:rounded-button file:bg-selected file:px-3 file:py-2 file:text-primary"
          onChange={(event) => {
            const file = event.currentTarget.files?.[0]
            event.currentTarget.value = ''
            if (!file) return
            edit.reset()
            const error = validateAvatarFile(file)
            setValidation(error)
            setPreview(error ? undefined : { file, url: URL.createObjectURL(file) })
          }}
        />
      </div>
      {preview && (
        <div className="flex flex-wrap items-center gap-3">
          <Avatar name="Предпросмотр фотографии" src={preview.url} size="lg" loading="eager" />
          <Button
            size="sm"
            disabled={busy || confirmRemoval || Boolean(edit.retry)}
            onClick={() => void edit.run({ file: preview.file })}
          >
            Загрузить фотографию
          </Button>
          {!busy && (
            <Button
              size="sm"
              variant="ghost"
              onClick={() => {
                setPreview(undefined)
                edit.reset()
              }}
            >
              Убрать предпросмотр
            </Button>
          )}
        </div>
      )}
      {avatarUrl && !confirmRemoval && (
        <Button
          size="sm"
          variant="secondary"
          disabled={busy || edit.retry === 'refresh'}
          onClick={() => setConfirmRemoval(true)}
        >
          Удалить фотографию
        </Button>
      )}
      {confirmRemoval && (
        <div
          role="group"
          aria-label="Подтверждение удаления"
          className="flex flex-wrap items-center gap-2"
        >
          <p className="text-sm">Удалить фотографию профиля?</p>
          <Button
            size="sm"
            variant="danger"
            onClick={() => {
              setConfirmRemoval(false)
              setValidation(undefined)
              void edit.run({ remove: true })
            }}
          >
            Да, удалить
          </Button>
          <Button size="sm" variant="ghost" onClick={() => setConfirmRemoval(false)}>
            Оставить фотографию
          </Button>
        </div>
      )}
      {edit.stage && (
        <p role="status" className="text-sm">
          {stages[edit.stage]}
        </p>
      )}
      {(edit.stage === 'link' || edit.stage === 'upload') && (
        <Button size="sm" variant="secondary" onClick={edit.cancel}>
          Отменить загрузку
        </Button>
      )}
      {edit.notice && (
        <p role="status" className="text-sm">
          {edit.notice}
        </p>
      )}
      {(validation || edit.error) && (
        <p role="alert" className="text-sm text-error">
          {validation || edit.error}
        </p>
      )}
      {edit.retry === 'confirm' && (
        <Button
          size="sm"
          variant="secondary"
          disabled={confirmRemoval}
          onClick={() => void edit.confirmAgain()}
        >
          Повторить подтверждение
        </Button>
      )}
      {edit.retry === 'refresh' && (
        <Button size="sm" variant="secondary" onClick={() => void edit.run({ refresh: true })}>
          Обновить профиль
        </Button>
      )}
    </section>
  )
}
