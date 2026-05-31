import { useActivity } from '@kanban/core'
import { Avatar, Modal, Spinner } from '@kanban/ui'

function relativeTime(iso: string): string {
  const then = new Date(iso).getTime()
  const secs = Math.max(0, Math.floor((Date.now() - then) / 1000))
  if (secs < 60) return `${secs}s ago`
  const mins = Math.floor(secs / 60)
  if (mins < 60) return `${mins}m ago`
  const hours = Math.floor(mins / 60)
  if (hours < 24) return `${hours}h ago`
  return `${Math.floor(hours / 24)}d ago`
}

export function ActivityModal({ wsId, onClose }: { wsId: string; onClose: () => void }) {
  const { data, isLoading } = useActivity(wsId)
  const activity = data?.activity ?? []

  return (
    <Modal open onClose={onClose} title="Activity">
      {isLoading ? (
        <div className="flex justify-center py-6">
          <Spinner className="h-5 w-5" />
        </div>
      ) : activity.length === 0 ? (
        <p className="py-4 text-sm text-muted-foreground">No activity yet.</p>
      ) : (
        <ul className="max-h-96 space-y-3 overflow-y-auto">
          {activity.map((a) => {
            const who = a.actorName || a.actorEmail || 'Someone'
            return (
              <li key={a.id} className="flex items-center gap-3 text-sm">
                <Avatar name={who} size={24} />
                <span className="flex-1">
                  <span className="font-medium">{who}</span>{' '}
                  <span className="text-muted-foreground">
                    {a.action} {a.resource}
                  </span>
                </span>
                <span className="text-xs text-muted-foreground">{relativeTime(a.createdAt)}</span>
              </li>
            )
          })}
        </ul>
      )}
    </Modal>
  )
}
