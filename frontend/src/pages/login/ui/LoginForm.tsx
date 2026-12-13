import { useRef, useState } from 'react'
import type { FormEvent } from 'react'

import { Eye, EyeOff, LockKeyhole } from 'lucide-react'

import { loginSession } from '@/entities/session'
import { normalizeApiError } from '@/shared/api'
import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'

export function LoginForm() {
  const submitted = useRef(false)
  const [pending, setPending] = useState(false)
  const [visible, setVisible] = useState(false)
  const [errors, setErrors] = useState<{ email?: string; password?: string }>({})
  const [failure, setFailure] = useState('')

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitted.current) {
      return
    }

    const form = event.currentTarget
    const fields = new FormData(form)
    const email = String(fields.get('email')).trim()
    const password = String(fields.get('password'))
    const length = Array.from(password).length
    const emailError =
      email && email.length <= 254 && /^[^\s@]+@[^\s@]+$/.test(email)
        ? undefined
        : 'Введите корректный адрес почты.'
    const passwordError =
      length >= 1 && length <= 128 ? undefined : 'Введите пароль длиной от 1 до 128 символов.'
    setErrors({ email: emailError, password: passwordError })
    setFailure('')
    if (emailError || passwordError) {
      const field = form.elements.namedItem(emailError ? 'email' : 'password')
      if (field instanceof HTMLInputElement) {
        field.focus()
      }
      return
    }

    submitted.current = true
    setPending(true)
    try {
      await loginSession({ email, password })
    } catch (error) {
      const { status } = normalizeApiError(error)
      switch (status) {
        case 401:
          setFailure('Неверный email или пароль.')
          break
        case 429:
          setFailure('Слишком много попыток входа. Повторите позже.')
          break
        case 403:
          setFailure('Вход с этого адреса приложения запрещён.')
          break
        case 400:
          setFailure('Проверьте формат адреса почты и пароля.')
          break
        default:
          setFailure('Сервис входа временно недоступен. Повторите попытку.')
      }
    } finally {
      submitted.current = false
      setPending(false)
    }
  }

  return (
    <form noValidate onSubmit={(event) => void submit(event)} className="flex flex-col gap-5">
      <Input
        name="email"
        label="Университетская почта"
        placeholder="name@example.edu"
        type="email"
        autoComplete="email"
        autoCapitalize="none"
        spellCheck={false}
        required
        disabled={pending}
        error={errors.email}
        className="h-12 text-base"
      />
      <Input
        id="login-password"
        name="password"
        label="Пароль"
        placeholder="Введите пароль"
        type={visible ? 'text' : 'password'}
        autoComplete="current-password"
        required
        disabled={pending}
        error={errors.password}
        className="h-12 text-base"
        endAdornment={
          <Button
            variant="ghost"
            aria-label={visible ? 'Скрыть пароль' : 'Показать пароль'}
            aria-controls="login-password"
            onClick={() => setVisible((previous) => !previous)}
            className="size-11 p-0 lg:h-11"
          >
            {visible ? (
              <EyeOff size={20} aria-hidden="true" />
            ) : (
              <Eye size={20} aria-hidden="true" />
            )}
          </Button>
        }
      />
      {failure && (
        <p role="alert" className="text-sm text-error">
          {failure}
        </p>
      )}
      <Button type="submit" size="lg" loading={pending} className="w-full font-extrabold">
        <LockKeyhole size={18} aria-hidden="true" />
        Войти через МИРЭА
      </Button>
    </form>
  )
}
