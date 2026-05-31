'use client'

import { useParams } from 'next/navigation'
import { BoardView } from '@kanban/views'

export default function BoardPage() {
  const { wsId, boardId } = useParams<{ wsId: string; boardId: string }>()

  return <BoardView wsId={wsId} boardId={boardId} />
}
