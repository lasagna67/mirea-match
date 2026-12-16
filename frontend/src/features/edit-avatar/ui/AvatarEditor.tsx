import { useEffect, useId, useRef, useState } from 'react'
import { FileText, Plus, X } from 'lucide-react'
import { createPortal } from 'react-dom'

import type { ProfileMedia } from '@/entities/profile'
import type { Role } from '@/entities/session'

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
  target = 'avatar',
  demoRole,
}: {
  userId: string
  name: string
  avatarUrl?: string | null
  showCurrent?: boolean
  target?: ProfileMedia
  demoRole?: Role
}) {
  const inputId = useId()
  const fileInput = useRef<HTMLInputElement>(null)
  const [preview, setPreview] = useState<{ file: File; url: string }>()
  const [validation, setValidation] = useState<string>()
  const [confirmRemoval, setConfirmRemoval] = useState(false)
  const edit = useAvatarEdit(userId, () => setPreview(undefined), target, demoRole)
  const resume = target === 'resume'
  const busy = edit.stage !== undefined
  const previewUrl = preview?.url

  useEffect(() => {
    if (previewUrl) return () => URL.revokeObjectURL(previewUrl)
  }, [previewUrl])

  return (
    <section aria-label={resume ? 'Резюме' : 'Фотография профиля'} className="min-w-0 space-y-3">
      <div
        className={
          resume
            ? 'flex flex-wrap items-center gap-2'
            : preview && !avatarUrl
              ? 'hidden'
              : 'group relative w-full max-w-64'
        }
      >
        {!resume && avatarUrl && (
          <div className="relative aspect-square w-full max-w-64 overflow-hidden rounded-button border border-input-border">
            <img src={avatarUrl} alt={name} className="size-full object-cover" />
            <button
              type="button"
              aria-label="Удалить фотографию"
              disabled={busy || confirmRemoval || edit.retry === 'refresh'}
              onClick={() => setConfirmRemoval(true)}
              className="absolute top-2 right-2 z-10 grid size-8 place-items-center rounded-full border border-border bg-background text-foreground disabled:opacity-50"
            >
              <X size={16} />
            </button>
          </div>
        )}
        {resume && (
          <Button
            size="sm"
            variant="secondary"
            disabled={busy || confirmRemoval || edit.retry === 'refresh'}
            onClick={() => fileInput.current?.click()}
          >
            Загрузить резюме
          </Button>
        )}
        {!resume && !avatarUrl && (
          <label
            htmlFor={inputId}
            className="flex aspect-square w-full flex-col items-center justify-center gap-2 rounded-button border border-dashed border-input-border bg-selected p-2 text-center text-sm font-bold text-primary group-focus-within:ring-2 group-focus-within:ring-primary"
          >
            <Plus size={24} aria-hidden="true" />
            Загрузить фото
          </label>
        )}
        <input
          ref={fileInput}
          id={inputId}
          aria-label={resume ? 'Загрузить резюме' : avatarUrl ? 'Заменить фотографию' : undefined}
          type="file"
          accept={
            resume ? (demoRole ? 'application/pdf,.pdf' : undefined) : avatarMimeTypes.join(',')
          }
          disabled={busy || confirmRemoval || edit.retry === 'refresh'}
          className={
            resume
              ? 'hidden'
              : 'absolute inset-0 size-full cursor-pointer opacity-0 disabled:cursor-default'
          }
          onChange={(event) => {
            const file = event.currentTarget.files?.[0]
            event.currentTarget.value = ''
            if (!file) return
            edit.reset()
            const error = resume
              ? !file.size ||
                file.size > 10 * 1024 * 1024 ||
                (demoRole && file.type !== 'application/pdf')
                ? demoRole
                  ? 'Для демопроверки используйте PDF до 10 МиБ.'
                  : 'Размер файла должен быть от 1 байта до 10 МиБ.'
                : undefined
              : validateAvatarFile(file)
            setValidation(error)
            if (resume) {
              if (!error) void edit.run({ file })
            } else {
              setPreview(error ? undefined : { file, url: URL.createObjectURL(file) })
            }
          }}
        />
      </div>
      {resume && avatarUrl && (
        <div className="flex min-w-0 items-center gap-3 rounded-button border border-border bg-background p-3">
          <a
            className="flex min-w-0 flex-1 items-center gap-3 text-sm font-bold text-primary hover:underline"
            href={avatarUrl}
            target="_blank"
            rel="noreferrer"
          >
            <FileText size={20} className="shrink-0" aria-hidden="true" />
            <span className="truncate">Резюме</span>
          </a>
          <button
            type="button"
            aria-label="Удалить резюме"
            disabled={busy || confirmRemoval || edit.retry === 'refresh'}
            onClick={() => setConfirmRemoval(true)}
            className="grid size-8 shrink-0 place-items-center rounded-full text-muted hover:bg-selected hover:text-foreground disabled:opacity-50"
          >
            <X size={16} />
          </button>
        </div>
      )}
      {preview && !resume && (
        <div className="space-y-3">
          <div className="relative aspect-square w-full max-w-64 overflow-hidden rounded-button border border-input-border">
            <img
              src={preview.url}
              alt="Предпросмотр фотографии"
              className="size-full object-cover"
            />
            <button
              type="button"
              aria-label="Загрузить фотографию"
              disabled={busy || confirmRemoval || Boolean(edit.retry)}
              onClick={() => void edit.run({ file: preview.file })}
              className="absolute right-2 bottom-2 grid size-8 place-items-center rounded-full border border-border bg-background text-foreground disabled:opacity-50"
            >
              <Plus size={16} aria-hidden="true" />
            </button>
            <button
              type="button"
              aria-label="Убрать предпросмотр"
              disabled={busy || confirmRemoval}
              onClick={() => {
                setPreview(undefined)
                edit.reset()
              }}
              className="absolute top-2 right-2 grid size-8 place-items-center rounded-full border border-border bg-background text-foreground disabled:opacity-50"
            >
              <X size={16} />
            </button>
          </div>
        </div>
      )}
      {confirmRemoval &&
        createPortal(
          <dialog
            ref={(dialog) => {
              dialog?.showModal()
            }}
            aria-labelledby={`${inputId}-delete-title`}
            onClose={() => setConfirmRemoval(false)}
            className="m-auto w-[calc(100%-32px)] max-w-xs rounded-card border border-border bg-background p-5 text-foreground shadow-xl backdrop:bg-black/40"
          >
            <h2 id={`${inputId}-delete-title`} className="text-center text-lg font-extrabold">
              {resume ? 'Удалить резюме?' : 'Удалить фотографию?'}
            </h2>
            <div className="mt-5 grid grid-cols-2 gap-3">
              <Button
                size="sm"
                variant="secondary"
                autoFocus
                onClick={() => setConfirmRemoval(false)}
              >
                Отмена
              </Button>
              <Button
                size="sm"
                variant="danger"
                onClick={() => {
                  setConfirmRemoval(false)
                  setValidation(undefined)
                  void edit.run({ remove: true })
                }}
              >
                Удалить
              </Button>
            </div>
          </dialog>,
          document.body,
        )}
      {edit.stage && (
        <p role="status" className="text-sm">
          {resume ? 'Обновляем резюме…' : stages[edit.stage]}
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
