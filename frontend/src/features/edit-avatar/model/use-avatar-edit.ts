import { useEffect, useRef, useState } from 'react'

import {
  confirmAvatarUpload,
  createAvatarUploadURL,
  removeAvatar,
  uploadAvatar,
  useRefreshOwnAvatar,
} from '@/entities/profile'
import { realSessionRecovery, useSessionStore } from '@/entities/session'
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

export function useAvatarEdit(userId: string, clearFile: () => void) {
  const refresh = useRefreshOwnAvatar(userId)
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
    const session = realSessionRecovery.current()
    if (active.current || !session || useSessionStore.getState().account?.userId !== userId) {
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
        const signed = await createAvatarUploadURL({ sizeBytes: action.file.size }, signal)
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
        await removeAvatar(signal)
      }

      signal.throwIfAborted()
      if (objectKey !== undefined) {
        step = 'confirm'
        setStage(step)
        await confirmAvatarUpload({ objectKey }, signal)
      }

      signal.throwIfAborted()
      pending.current = null
      clearFile()
      step = 'refresh'
      setStage(step)
      await refresh(signal, 'remove' in action)
      setNotice('remove' in action ? 'Фотография удалена.' : 'Профиль обновлён.')
    } catch (failure) {
      if (signal.aborted) {
        if (controller.signal.aborted && !session.signal.aborted) setNotice('Загрузка отменена.')
        return
      }
      const expired =
        step === 'upload' && failure instanceof Error && failure.message === 'AVATAR_URL_EXPIRED'
      setError(expired ? 'Срок ссылки истёк. Загрузите фотографию снова.' : messages[step])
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
