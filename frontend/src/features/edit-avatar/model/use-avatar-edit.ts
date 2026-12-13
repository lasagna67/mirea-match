import { useEffect, useRef, useState } from 'react'

import {
  confirmProfileMedia,
  createProfileMediaURL,
  removeProfileMedia,
  uploadAvatar,
  useRefreshOwnAvatar,
  getProfileSession,
} from '@/entities/profile'
import type { ProfileMedia } from '@/entities/profile'
import type { Role } from '@/entities/session'
import { normalizeApiError } from '@/shared/api'

const messages = {
  link: 'Не удалось получить ссылку для загрузки.',
  upload: 'Не удалось загрузить фотографию.',
  confirm: 'Не удалось подтвердить загрузку фотографии.',
  remove: 'Не удалось удалить фотографию.',
  refresh: 'Изменение сохранено. Не удалось обновить профиль.',
}

type Stage = keyof typeof messages
type Action = { file: File } | { objectKey: string } | { remove: true } | { refresh: true }

export function useAvatarEdit(
  userId: string,
  clearFile: () => void,
  target: ProfileMedia = 'avatar',
  demoRole?: Role,
) {
  const refresh = useRefreshOwnAvatar(userId, demoRole)
  const active = useRef<AbortController | null>(null)
  const pending = useRef<{ objectKey: string; session: AbortSignal } | null>(null)
  const [stage, setStage] = useState<Stage>()
  const [error, setError] = useState<string>()
  const [retry, setRetry] = useState<'confirm' | 'refresh'>()
  const [notice, setNotice] = useState<string>()

  useEffect(() => {
    return () => active.current?.abort()
  }, [])

  function reset() {
    pending.current = null
    setError(undefined)
    setRetry(undefined)
    setNotice(undefined)
  }

  async function run(action: Action) {
    const session = getProfileSession(userId, demoRole)
    if (active.current || !session) {
      return
    }

    const controller = new AbortController()
    active.current = controller
    const signal = AbortSignal.any([controller.signal, session.signal])
    let step: Stage = 'file' in action ? 'link' : 'remove' in action ? 'remove' : 'refresh'
    let objectKey: string | undefined
    setError(undefined)
    setRetry(undefined)
    setNotice(undefined)

    try {
      if ('file' in action) {
        pending.current = null
        setStage(step)
        const signed = await createProfileMediaURL(target, action.file.size, signal, demoRole)
        signal.throwIfAborted()
        step = 'upload'
        setStage(step)
        await uploadAvatar(signed.uploadUrl, action.file, signal)
        objectKey = signed.objectKey
      } else if ('objectKey' in action) {
        if (pending.current?.session !== session.signal) return
        objectKey = action.objectKey
      } else if ('remove' in action) {
        pending.current = null
        setStage(step)
        await removeProfileMedia(target, signal, demoRole)
      }

      signal.throwIfAborted()
      if (objectKey !== undefined) {
        step = 'confirm'
        setStage(step)
        await confirmProfileMedia(target, objectKey, signal, demoRole)
      }

      signal.throwIfAborted()
      pending.current = null
      clearFile()
      step = 'refresh'
      setStage(step)
      await refresh(signal, 'remove' in action && (target === 'avatar' || target === 1))
      setNotice(
        'remove' in action
          ? target === 'resume'
            ? 'Резюме удалено.'
            : 'Фотография удалена.'
          : 'Профиль обновлён.',
      )
    } catch (failure) {
      if (signal.aborted) {
        if (controller.signal.aborted && !session.signal.aborted) setNotice('Загрузка отменена.')
        return
      }
      const expired =
        step === 'upload' && failure instanceof Error && failure.message === 'AVATAR_URL_EXPIRED'
      setError(
        expired
          ? 'Срок ссылки истёк. Загрузите фотографию снова.'
          : target === 'resume'
            ? 'Не удалось сохранить изменение резюме.'
            : messages[step],
      )
      if (step === 'refresh') setRetry('refresh')
      if (step === 'confirm' && objectKey !== undefined) {
        const { status } = normalizeApiError(failure)
        if (status === undefined || status === 401 || status >= 500) {
          pending.current = { objectKey, session: session.signal }
          setRetry('confirm')
        }
      }
    } finally {
      active.current = null
      setStage(undefined)
    }
  }

  return {
    stage,
    error,
    notice,
    retry,
    reset,
    run,
    confirmAgain: () => pending.current && run({ objectKey: pending.current.objectKey }),
    cancel: () => active.current?.abort(),
  }
}
