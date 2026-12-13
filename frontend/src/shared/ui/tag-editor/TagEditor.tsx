import { useState } from 'react'
import { Check, Plus } from 'lucide-react'

import { cn } from '@/shared/lib/cn'

type TagEditorProps = {
  title: string
  options: string[]
  value: string[]
  onChange: (value: string[]) => void
  allowCustom?: boolean
  labels?: ReadonlyMap<string, string>
}

export function TagEditor({
  title,
  options,
  value,
  onChange,
  allowCustom = true,
  labels,
}: TagEditorProps) {
  const [custom, setCustom] = useState('')

  const tags = Array.from(new Set([...options, ...value]))

  function toggle(tag: string) {
    onChange(value.includes(tag) ? value.filter((item) => item !== tag) : [...value, tag])
  }

  function addCustom() {
    const tag = custom.trim()

    if (!tag) return

    const existing = tags.find((item) => item.toLowerCase() === tag.toLowerCase())

    const selectedTag = existing ?? tag

    if (!value.includes(selectedTag)) {
      onChange([...value, selectedTag])
    }

    setCustom('')
  }

  return (
    <fieldset className="min-w-0 space-y-3">
      <legend className="text-sm font-extrabold text-foreground">{title}</legend>

      <div className="flex flex-wrap gap-2">
        {tags.map((tag) => {
          const selected = value.includes(tag)

          return (
            <button
              key={tag}
              type="button"
              aria-pressed={selected}
              onClick={() => toggle(tag)}
              className={cn(
                'inline-flex min-h-9 items-center gap-1.5 rounded-pill border px-3 py-1.5 text-sm font-medium transition-colors',
                selected
                  ? 'border-primary bg-selected text-primary'
                  : 'border-input-border bg-background text-secondary',
              )}
            >
              {labels?.get(tag) ?? tag}

              {selected && <Check size={14} />}
            </button>
          )
        })}
      </div>

      {allowCustom && (
        <div className="flex gap-2">
          <input
            value={custom}
            maxLength={40}
            aria-label={`Добавить: ${title}`}
            placeholder="Добавить свой вариант"
            onChange={(event) => setCustom(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter') {
                event.preventDefault()
                addCustom()
              }
            }}
            className="min-w-0 flex-1 rounded-button border border-input-border bg-surface px-3 py-2 text-base outline-none focus:border-primary"
          />

          <button
            type="button"
            aria-label="Добавить тег"
            disabled={!custom.trim()}
            onClick={addCustom}
            className="grid size-11 place-items-center rounded-button bg-selected text-primary disabled:opacity-40"
          >
            <Plus size={20} />
          </button>
        </div>
      )}
    </fieldset>
  )
}
