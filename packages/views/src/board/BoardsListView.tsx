import { type FormEvent, useState } from 'react'
import {
  ApiError,
  useBoards,
  useCreateBoard,
  useMounted,
  useNavigation,
  useRealtime,
} from '@kanban/core'
import {
  Button,
  Card,
  CardHeader,
  CardTitle,
  Input,
  Modal,
  Spinner,
} from '@kanban/ui'
import { ArrowLeft, Plus } from 'lucide-react'

export function BoardsListView({ wsId }: { wsId: string }) {
  const nav = useNavigation()
  const mounted = useMounted()
  useRealtime(wsId)
  const { data, isLoading, isError, error } = useBoards(wsId)
  const createBoard = useCreateBoard(wsId)
  const [open, setOpen] = useState(false)
  const [name, setName] = useState('')

  function onCreate(e: FormEvent) {
    e.preventDefault()
    const trimmed = name.trim()
    if (!trimmed) return
    createBoard.mutate(
      { name: trimmed },
      {
        onSuccess: () => {
          setName('')
          setOpen(false)
        },
      },
    )
  }

  const loadError = isError && error instanceof ApiError ? error.message : null
  const createError =
    createBoard.error instanceof ApiError ? createBoard.error.message : null

  return (
    <div className="mx-auto min-h-dvh max-w-5xl px-4 py-10">
      <header className="mb-8 flex items-center justify-between">
        <div>
          <button
            type="button"
            className="mb-2 inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
            onClick={() => nav.push('/dashboard')}
          >
            <ArrowLeft className="h-4 w-4" />
            Dashboard
          </button>
          <h1 className="text-2xl font-semibold tracking-tight">Boards</h1>
        </div>
        <Button size="sm" onClick={() => setOpen(true)}>
          <Plus className="h-4 w-4" />
          New board
        </Button>
      </header>

      {!mounted || isLoading ? (
        <div className="flex min-h-40 items-center justify-center">
          <Spinner className="h-6 w-6" />
        </div>
      ) : loadError ? (
        <p className="text-sm text-destructive">{loadError}</p>
      ) : !data || data.boards.length === 0 ? (
        <div className="rounded-lg border border-dashed border-border p-10 text-center">
          <p className="text-sm text-muted-foreground">
            No boards yet. Create your first board to get started.
          </p>
        </div>
      ) : (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {data.boards.map((board) => (
            <Card
              key={board.id}
              className="cursor-pointer transition-colors hover:bg-muted/40"
              onClick={() => nav.push('/w/' + wsId + '/b/' + board.id)}
            >
              <CardHeader>
                <CardTitle className="text-base">{board.name}</CardTitle>
              </CardHeader>
            </Card>
          ))}
        </div>
      )}

      <Modal open={open} onClose={() => setOpen(false)} title="New board">
        <form className="space-y-4" onSubmit={onCreate}>
          <Input
            placeholder="Board name"
            value={name}
            autoFocus
            onChange={(e) => setName(e.target.value)}
          />
          {createError ? <p className="text-sm text-destructive">{createError}</p> : null}
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={() => setOpen(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={createBoard.isPending || !name.trim()}>
              {createBoard.isPending ? <Spinner /> : 'Create'}
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
