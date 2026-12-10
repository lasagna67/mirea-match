import { MessageCircle } from 'lucide-react'
import { Navigate } from 'react-router'

import { useDemoSessionStore } from '@/entities/session'

import { ChatList } from '@/widgets/chat-list'

import { PageHeader } from '@/shared/ui/page-header'

export function ChatsPage() {
  const role = useDemoSessionStore((state) => state.role)

  if (role !== 'student' && role !== 'teacher') {
    return <Navigate to="/events" replace />
  }

  return (
    <section className="flex h-full min-h-0 min-w-0 flex-col overflow-hidden bg-background">
      <PageHeader title="Сообщения" className="shrink-0 border-b border-border" />

      <div className="grid min-h-0 min-w-0 flex-1 grid-cols-1 grid-rows-[minmax(0,1fr)] md:grid-cols-[320px_minmax(0,1fr)] xl:grid-cols-[360px_minmax(0,1fr)]">
        {/* Список диалогов */}
        <div className="min-h-0 min-w-0 overflow-hidden md:border-r md:border-border">
          <ChatList role={role} />
        </div>

        {/* Desktop placeholder */}
        <section className="hidden min-h-0 min-w-0 items-center justify-center bg-surface p-8 md:flex">
          <div className="max-w-xs space-y-3 text-center">
            <div className="mx-auto flex size-16 items-center justify-center rounded-full bg-selected text-primary">
              <MessageCircle size={30} />
            </div>

            <h2 className="text-xl font-extrabold text-foreground">Выбери диалог</h2>

            <p className="text-sm leading-relaxed text-muted">Здесь откроется личная переписка.</p>
          </div>
        </section>
      </div>
    </section>
  )
}
