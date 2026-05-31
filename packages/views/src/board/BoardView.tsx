import { type FormEvent, useMemo, useState } from 'react'
import {
  ApiError,
  fractionalPosition,
  useBoardView,
  useCreateColumn,
  useCreateIssue,
  useLabels,
  useMembers,
  useMounted,
  useMoveIssue,
  useNavigation,
  usePresence,
  useRealtime,
} from '@kanban/core'
import type { Column, Issue, Label, Member } from '@kanban/core'
import { Avatar, Badge, Button, Input, Spinner, cn } from '@kanban/ui'
import { ArrowLeft, Plus } from 'lucide-react'
import { ActivityModal } from './ActivityModal'
import {
  DndContext,
  DragOverlay,
  PointerSensor,
  closestCorners,
  useDroppable,
  useSensor,
  useSensors,
  type DragEndEvent,
  type DragOverEvent,
  type DragStartEvent,
} from '@dnd-kit/core'
import { SortableContext, useSortable, verticalListSortingStrategy } from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import { IssueModal } from './IssueModal'

const COLUMN_PREFIX = 'column:'
const byPosition = (a: Issue, b: Issue) => a.position - b.position

function groupIssues(columns: Column[], issues: Issue[]): Record<string, Issue[]> {
  const map: Record<string, Issue[]> = {}
  for (const col of columns) map[col.id] = []
  for (const issue of issues) (map[issue.columnId] ??= []).push(issue)
  for (const list of Object.values(map)) list.sort(byPosition)

  return map
}

export function BoardView({ wsId, boardId }: { wsId: string; boardId: string }) {
  const nav = useNavigation()
  const mounted = useMounted()
  useRealtime(wsId) // live updates: WS change events invalidate this workspace's queries
  const { data, isLoading, isError, error } = useBoardView(wsId, boardId)
  const labelsQuery = useLabels(wsId)
  const membersQuery = useMembers(wsId)
  const createColumn = useCreateColumn(wsId, boardId)
  const moveIssue = useMoveIssue(wsId, boardId)

  const present = usePresence(wsId)
  const [openIssueId, setOpenIssueId] = useState<string | null>(null)
  const [showActivity, setShowActivity] = useState(false)
  const [addingColumn, setAddingColumn] = useState(false)
  const [columnName, setColumnName] = useState('')
  const [activeId, setActiveId] = useState<string | null>(null)
  // Local board state during a drag (live cross-column preview). null when idle,
  // so rendering reads straight from server data (no resync flash).
  const [dragItems, setDragItems] = useState<Record<string, Issue[]> | null>(null)

  const columns = useMemo(
    () => (data ? [...data.columns].sort((a, b) => a.position - b.position) : []),
    [data],
  )
  const baseItems = useMemo(
    () => (data ? groupIssues(columns, data.issues) : {}),
    [data, columns],
  )
  const displayItems = dragItems ?? baseItems

  const labelsById = useMemo(() => {
    const map = new Map<string, Label>()
    for (const label of labelsQuery.data?.labels ?? []) map.set(label.id, label)

    return map
  }, [labelsQuery.data])

  const membersById = useMemo(() => {
    const map = new Map<string, Member>()
    for (const member of membersQuery.data?.members ?? []) map.set(member.memberId, member)

    return map
  }, [membersQuery.data])

  const presentMembers = useMemo(() => {
    const byUser = new Map<string, Member>()
    for (const member of membersQuery.data?.members ?? []) byUser.set(member.userId, member)

    return present.map((uid) => byUser.get(uid)).filter((m): m is Member => Boolean(m))
  }, [present, membersQuery.data])

  const labelsByIssue = useMemo(() => {
    const map = new Map<string, Label[]>()
    for (const link of data?.issueLabels ?? []) {
      const label = labelsById.get(link.labelId)
      if (!label) continue
      const list = map.get(link.issueId) ?? []
      list.push(label)
      map.set(link.issueId, list)
    }

    return map
  }, [data, labelsById])

  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 5 } }))

  const activeIssue = useMemo(() => {
    if (!activeId) return null
    for (const list of Object.values(displayItems)) {
      const found = list.find((i) => i.id === activeId)
      if (found) return found
    }

    return null
  }, [activeId, displayItems])

  function columnOf(items: Record<string, Issue[]>, issueId: string): string | null {
    for (const [colId, list] of Object.entries(items)) {
      if (list.some((i) => i.id === issueId)) return colId
    }

    return null
  }

  function resolveOverColumn(items: Record<string, Issue[]>, overId: string): string | null {
    return overId.startsWith(COLUMN_PREFIX) ? overId.slice(COLUMN_PREFIX.length) : columnOf(items, overId)
  }

  function onDragStart(e: DragStartEvent) {
    setActiveId(String(e.active.id))
    setDragItems(baseItems)
  }

  function onDragOver(e: DragOverEvent) {
    if (!e.over) return
    const activeKey = String(e.active.id)
    const overId = String(e.over.id)
    setDragItems((prev) => {
      const items = prev ?? baseItems
      const fromCol = columnOf(items, activeKey)
      const toCol = resolveOverColumn(items, overId)
      if (!fromCol || !toCol || fromCol === toCol) return items
      const fromList = items[fromCol] ?? []
      const moving = fromList.find((i) => i.id === activeKey)
      if (!moving) return items
      const toList = items[toCol] ?? []
      let insertAt = toList.length
      if (!overId.startsWith(COLUMN_PREFIX)) {
        const idx = toList.findIndex((i) => i.id === overId)
        if (idx >= 0) insertAt = idx
      }
      const nextTo = [...toList]
      nextTo.splice(insertAt, 0, moving)

      return {
        ...items,
        [fromCol]: fromList.filter((i) => i.id !== activeKey),
        [toCol]: nextTo,
      }
    })
  }

  function onDragEnd(e: DragEndEvent) {
    const activeKey = String(e.active.id)
    const over = e.over
    const items = dragItems ?? baseItems
    setActiveId(null)
    setDragItems(null)
    if (!over) return

    const overId = String(over.id)
    const col = columnOf(items, activeKey)
    if (!col) return

    let list = items[col] ?? []
    // Same-column reorder: place active at the over card's index.
    if (!overId.startsWith(COLUMN_PREFIX) && overId !== activeKey && columnOf(items, overId) === col) {
      const from = list.findIndex((i) => i.id === activeKey)
      const to = list.findIndex((i) => i.id === overId)
      if (from >= 0 && to >= 0 && from !== to) {
        list = [...list]
        const moved = list.splice(from, 1)[0]
        if (moved) list.splice(to, 0, moved)
      }
    }

    const index = list.findIndex((i) => i.id === activeKey)
    if (index < 0) return
    const prevPos = index > 0 ? (list[index - 1]?.position ?? null) : null
    const nextPos = index < list.length - 1 ? (list[index + 1]?.position ?? null) : null

    // No-op if it ended exactly where it started.
    const original = baseItems[col]?.findIndex((i) => i.id === activeKey) ?? -1
    const sameColumn = columnOf(baseItems, activeKey) === col
    if (sameColumn && original === index) return

    moveIssue.mutate({ issueId: activeKey, columnId: col, position: fractionalPosition(prevPos, nextPos) })
  }

  function onAddColumn(e: FormEvent) {
    e.preventDefault()
    const name = columnName.trim()
    if (!name) return
    createColumn.mutate(
      { name },
      {
        onSuccess: () => {
          setColumnName('')
          setAddingColumn(false)
        },
      },
    )
  }

  // Gate on `mounted` so server + first client render agree (token-gated query).
  if (!mounted || isLoading) {
    return (
      <div className="flex min-h-dvh items-center justify-center">
        <Spinner className="h-6 w-6" />
      </div>
    )
  }

  if (isError || !data) {
    const message = error instanceof ApiError ? error.message : 'Failed to load board'

    return (
      <div className="mx-auto max-w-5xl px-4 py-10">
        <p className="text-sm text-destructive">{message}</p>
      </div>
    )
  }

  return (
    <div className="flex min-h-dvh flex-col px-4 py-6">
      <header className="mb-6">
        <button
          type="button"
          className="mb-2 inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
          onClick={() => nav.push('/w/' + wsId)}
        >
          <ArrowLeft className="h-4 w-4" />
          Boards
        </button>
        <div className="flex items-center justify-between gap-4">
          <h1 className="text-2xl font-semibold tracking-tight">{data.board.name}</h1>
          <div className="flex items-center gap-3">
            {presentMembers.length > 0 ? (
              <div className="flex -space-x-2" title="Currently viewing">
                {presentMembers.slice(0, 5).map((m) => (
                  <div key={m.memberId} className="rounded-full ring-2 ring-background">
                    <Avatar name={m.name || m.email} size={28} />
                  </div>
                ))}
                {presentMembers.length > 5 ? (
                  <span className="flex h-7 items-center rounded-full bg-muted px-2 text-xs text-muted-foreground">
                    +{presentMembers.length - 5}
                  </span>
                ) : null}
              </div>
            ) : null}
            <Button variant="outline" size="sm" onClick={() => setShowActivity(true)}>
              Activity
            </Button>
          </div>
        </div>
      </header>

      <DndContext
        sensors={sensors}
        collisionDetection={closestCorners}
        onDragStart={onDragStart}
        onDragOver={onDragOver}
        onDragEnd={onDragEnd}
      >
        <div className="flex flex-1 gap-4 overflow-x-auto pb-4">
          {columns.map((column) => (
            <ColumnPanel
              key={column.id}
              wsId={wsId}
              boardId={boardId}
              column={column}
              issues={displayItems[column.id] ?? []}
              labelsByIssue={labelsByIssue}
              membersById={membersById}
              onOpenIssue={setOpenIssueId}
            />
          ))}

          <div className="w-72 shrink-0">
            {addingColumn ? (
              <form className="space-y-2 rounded-lg bg-muted/40 p-3" onSubmit={onAddColumn}>
                <Input
                  placeholder="Column name"
                  value={columnName}
                  autoFocus
                  onChange={(e) => setColumnName(e.target.value)}
                />
                <div className="flex justify-end gap-2">
                  <Button
                    type="button"
                    size="sm"
                    variant="ghost"
                    onClick={() => {
                      setAddingColumn(false)
                      setColumnName('')
                    }}
                  >
                    Cancel
                  </Button>
                  <Button type="submit" size="sm" disabled={createColumn.isPending || !columnName.trim()}>
                    {createColumn.isPending ? <Spinner /> : 'Add'}
                  </Button>
                </div>
              </form>
            ) : (
              <button
                type="button"
                className="flex w-full items-center gap-1 rounded-lg border border-dashed border-border p-3 text-sm text-muted-foreground hover:bg-muted/40"
                onClick={() => setAddingColumn(true)}
              >
                <Plus className="h-4 w-4" />
                Add column
              </button>
            )}
          </div>
        </div>

        <DragOverlay>
          {activeIssue ? (
            <div className="rotate-1 cursor-grabbing rounded-md border bg-card p-3 shadow-lg">
              <IssueCardBody
                issue={activeIssue}
                labels={labelsByIssue.get(activeIssue.id) ?? []}
                assignee={activeIssue.assigneeId ? membersById.get(activeIssue.assigneeId) : undefined}
              />
            </div>
          ) : null}
        </DragOverlay>
      </DndContext>

      {openIssueId ? (
        <IssueModal wsId={wsId} issueId={openIssueId} onClose={() => setOpenIssueId(null)} />
      ) : null}
      {showActivity ? <ActivityModal wsId={wsId} onClose={() => setShowActivity(false)} /> : null}
    </div>
  )
}

function ColumnPanel({
  wsId,
  boardId,
  column,
  issues,
  labelsByIssue,
  membersById,
  onOpenIssue,
}: {
  wsId: string
  boardId: string
  column: Column
  issues: Issue[]
  labelsByIssue: Map<string, Label[]>
  membersById: Map<string, Member>
  onOpenIssue: (issueId: string) => void
}) {
  const createIssue = useCreateIssue(wsId, boardId)
  const [title, setTitle] = useState('')
  const { setNodeRef } = useDroppable({ id: COLUMN_PREFIX + column.id })

  function onAddIssue(e: FormEvent) {
    e.preventDefault()
    const trimmed = title.trim()
    if (!trimmed) return
    createIssue.mutate({ columnId: column.id, title: trimmed }, { onSuccess: () => setTitle('') })
  }

  const createError = createIssue.error instanceof ApiError ? createIssue.error.message : null

  return (
    <div className="flex w-72 shrink-0 flex-col rounded-lg bg-muted/40 p-3">
      <div className="mb-3 flex items-center justify-between">
        <h2 className="text-sm font-medium">{column.name}</h2>
        <span className="text-xs text-muted-foreground">{issues.length}</span>
      </div>

      <SortableContext items={issues.map((i) => i.id)} strategy={verticalListSortingStrategy}>
        <div ref={setNodeRef} className="flex min-h-3 flex-col gap-2">
          {issues.map((issue) => (
            <SortableCard
              key={issue.id}
              issue={issue}
              labels={labelsByIssue.get(issue.id) ?? []}
              assignee={issue.assigneeId ? membersById.get(issue.assigneeId) : undefined}
              onOpen={() => onOpenIssue(issue.id)}
            />
          ))}
        </div>
      </SortableContext>

      <form className="mt-2" onSubmit={onAddIssue}>
        <Input placeholder="Add a card" value={title} onChange={(e) => setTitle(e.target.value)} />
        {createError ? <p className="mt-1 text-xs text-destructive">{createError}</p> : null}
        {title.trim() ? (
          <Button type="submit" size="sm" className="mt-2 w-full" disabled={createIssue.isPending}>
            {createIssue.isPending ? <Spinner /> : 'Add card'}
          </Button>
        ) : null}
      </form>
    </div>
  )
}

function SortableCard({
  issue,
  labels,
  assignee,
  onOpen,
}: {
  issue: Issue
  labels: Label[]
  assignee: Member | undefined
  onOpen: () => void
}) {
  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: issue.id,
  })
  const style = { transform: CSS.Transform.toString(transform), transition }

  return (
    <div
      ref={setNodeRef}
      style={style}
      {...attributes}
      {...listeners}
      onClick={onOpen}
      className={cn(
        'cursor-grab rounded-md border bg-card p-3 shadow-sm hover:bg-card/80 active:cursor-grabbing',
        isDragging && 'opacity-40',
      )}
    >
      <IssueCardBody issue={issue} labels={labels} assignee={assignee} />
    </div>
  )
}

function IssueCardBody({
  issue,
  labels,
  assignee,
}: {
  issue: Issue
  labels: Label[]
  assignee: Member | undefined
}) {
  return (
    <>
      <p className="text-sm font-medium">{issue.title}</p>
      {labels.length > 0 ? (
        <div className="mt-2 flex flex-wrap gap-1">
          {labels.map((label) => (
            <Badge
              key={label.id}
              variant="outline"
              style={label.color ? { borderColor: label.color, color: label.color } : undefined}
            >
              {label.name}
            </Badge>
          ))}
        </div>
      ) : null}
      {assignee ? (
        <div className="mt-2 flex justify-end">
          <Avatar name={assignee.name || assignee.email} size={24} />
        </div>
      ) : null}
    </>
  )
}
