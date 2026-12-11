import { searchModes } from '@/entities/discovery'

import type { SearchMode } from '@/entities/discovery'

import { cn } from '@/shared/lib/cn'

type SearchModesProps = {
  value: SearchMode
  onChange: (mode: SearchMode) => void
}

export function SearchModes({ value, onChange }: SearchModesProps) {
  return (
    <div role="group" aria-label="Режим поиска" className="grid grid-cols-3 gap-2">
      {searchModes.map((mode) => (
        <button
          key={mode.value}
          type="button"
          aria-pressed={value === mode.value}
          onClick={() => onChange(mode.value)}
          className={cn(
            'min-h-11 rounded-button border px-2 text-sm font-bold transition-colors',

            value === mode.value
              ? 'border-primary bg-primary text-on-primary'
              : 'border-border bg-surface text-secondary hover:border-primary',
          )}
        >
          {mode.label}
        </button>
      ))}
    </div>
  )
}
