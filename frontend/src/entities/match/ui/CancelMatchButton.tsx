import { useMutation, useQueryClient } from '@tanstack/react-query'

import { chatKeys } from '@/entities/chat'
import { discoveryKeys } from '@/entities/discovery'
import { Button } from '@/shared/ui/button'

import { matchApi } from '../api/match.api'
import { matchKeys } from '../api/match.queries'
import type { Match } from '../model/types'

export function CancelMatchButton({ match }: { match: Match }) {
  const cache = useQueryClient()
  const cancel = useMutation({
    mutationFn: () => matchApi.cancel(match.matchId),
    onSuccess: async (result) => {
      await cache.cancelQueries({ queryKey: matchKeys.detail(result.matchId) })
      cache.setQueryData(matchKeys.detail(result.matchId), result)
      // Drop previously authorized contact payloads immediately.
      await cache.cancelQueries({ queryKey: ['public-profile'] })
      cache.resetQueries({ queryKey: ['public-profile'] })
      await Promise.all([
        cache.invalidateQueries({ queryKey: matchKeys.lists() }),
        cache.invalidateQueries({ queryKey: matchKeys.incoming() }),
        cache.invalidateQueries({ queryKey: discoveryKeys.lists() }),
        cache.invalidateQueries({ queryKey: chatKeys.lists() }),
      ])
      if (match.chatId) {
        cache.removeQueries({ queryKey: chatKeys.detail(match.chatId) })
        cache.removeQueries({ queryKey: chatKeys.messages(match.chatId) })
      }
    },
  })
  if (match.status !== 'CONFIRMED') return null
  return (
    <div className="space-y-2">
      <Button
        size="sm"
        variant="ghost"
        loading={cancel.isPending}
        onClick={() => {
          if (!cancel.isPending && window.confirm('Отменить мэтч? Контакты станут недоступны.'))
            cancel.mutate()
        }}
      >
        Отменить мэтч
      </Button>
      {cancel.error && (
        <p role="alert" className="text-sm text-error">
          {cancel.error.message}
        </p>
      )}
    </div>
  )
}
