import { CheckCircle2, Circle } from 'lucide-react'

type ProfileProgressProps = {
  fields: readonly { id: string; label: string; completed: boolean }[]
}

export function ProfileProgress({ fields }: ProfileProgressProps) {
  const total = fields.length
  const completed = fields.filter((field) => field.completed).length
  const percentage = Math.round((completed / total) * 100)

  return (
    <section className="space-y-4 rounded-card bg-selected p-4 md:p-5">
      <div className="flex items-center justify-between gap-3">
        <div>
          <h2 className="text-sm font-extrabold text-foreground">Заполнение профиля</h2>

          <p className="mt-1 text-xs text-secondary">
            Заполнено {completed} из {total}
          </p>
        </div>

        <span className="text-2xl font-extrabold text-primary">{percentage}%</span>
      </div>

      <div
        role="progressbar"
        aria-label="Заполнение профиля"
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={percentage}
        aria-valuetext={`Заполнено ${completed} из ${total}`}
        className="flex gap-1"
      >
        {fields.map((field) => (
          <div
            key={field.id}
            className={`h-1.5 flex-1 rounded-full transition-colors ${
              field.completed ? 'bg-primary' : 'bg-input-border'
            }`}
          />
        ))}
      </div>

      <div className="grid gap-2 sm:grid-cols-2">
        {fields.map((field) => (
          <div key={field.id} className="flex items-center gap-2 text-sm">
            {field.completed ? (
              <CheckCircle2 size={17} aria-hidden="true" className="text-success" />
            ) : (
              <Circle size={17} aria-hidden="true" className="text-muted" />
            )}

            <span className="text-secondary">
              {field.label}
              <span className="sr-only"> — {field.completed ? 'заполнено' : 'не заполнено'}</span>
            </span>
          </div>
        ))}
      </div>
    </section>
  )
}
