'use client'

import { useParams } from 'next/navigation'
import { BoardsListView } from '@kanban/views'

export default function BoardsListPage() {
  const { wsId } = useParams<{ wsId: string }>()

  return <BoardsListView wsId={wsId} />
}
