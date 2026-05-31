import { type FormEvent, type KeyboardEvent, useEffect, useState } from 'react'
import {
  ApiError,
  useAddIssueLabel,
  useAssignIssue,
  useCreateComment,
  useIssueDetail,
  useLabels,
  useMembers,
  useRemoveIssueLabel,
  useUpdateIssue,
} from '@kanban/core'
import { Avatar, Badge, Button, Input, Modal, Popover, Spinner, Textarea } from '@kanban/ui'
import { Plus, X } from 'lucide-react'

export function IssueModal({
  wsId,
  issueId,
  onClose,
}: {
  wsId: string
  issueId: string
  onClose: () => void
}) {
  const { data, isLoading, isError, error } = useIssueDetail(wsId, issueId)
  const boardId = data?.issue.boardId ?? ''

  const updateIssue = useUpdateIssue(wsId, boardId)
  const addLabel = useAddIssueLabel(wsId, boardId)
  const removeLabel = useRemoveIssueLabel(wsId, boardId)
  const assignIssue = useAssignIssue(wsId, boardId)
  const createComment = useCreateComment(wsId)
  const labelsQuery = useLabels(wsId)
  const membersQuery = useMembers(wsId)

  const [title, setTitle] = useState('')
  const [content, setContent] = useState('')
  const [comment, setComment] = useState('')
  const [labelOpen, setLabelOpen] = useState(false)
  const [assigneeOpen, setAssigneeOpen] = useState(false)

  // Sync local editable state when the issue loads or changes.
  useEffect(() => {
    if (data) {
      setTitle(data.issue.title)
      setContent(data.issue.content)
    }
  }, [data])

  function saveTitle() {
    const trimmed = title.trim()
    if (!data || !trimmed || trimmed === data.issue.title) return
    updateIssue.mutate({ issueId, title: trimmed })
  }

  function onTitleKeyDown(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key === 'Enter') {
      e.preventDefault()
      e.currentTarget.blur()
    }
  }

  function saveContent() {
    if (!data || content === data.issue.content) return
    updateIssue.mutate({ issueId, content })
  }

  function onAddComment(e: FormEvent) {
    e.preventDefault()
    const trimmed = comment.trim()
    if (!trimmed) return
    createComment.mutate({ issueId, content: trimmed }, { onSuccess: () => setComment('') })
  }

  const mutationError = [
    updateIssue.error,
    addLabel.error,
    removeLabel.error,
    assignIssue.error,
    createComment.error,
  ].find((e): e is ApiError => e instanceof ApiError)
  const loadError = isError && error instanceof ApiError ? error.message : null

  const assignedLabelIds = new Set((data?.labels ?? []).map((label) => label.id))
  const availableLabels = (labelsQuery.data?.labels ?? []).filter(
    (label) => !assignedLabelIds.has(label.id),
  )
  const assignee = data?.issue.assigneeId
    ? (membersQuery.data?.members ?? []).find((m) => m.memberId === data.issue.assigneeId)
    : undefined

  return (
    <Modal open onClose={onClose} title="Issue">
      {isLoading ? (
        <div className="flex min-h-40 items-center justify-center">
          <Spinner className="h-6 w-6" />
        </div>
      ) : loadError || !data ? (
        <p className="text-sm text-destructive">{loadError ?? 'Failed to load issue'}</p>
      ) : (
        <div className="space-y-5">
          <div className="space-y-2">
            <Input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              onBlur={saveTitle}
              onKeyDown={onTitleKeyDown}
              className="text-base font-medium"
            />
          </div>

          <div className="space-y-2">
            <label className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
              Description
            </label>
            <Textarea
              value={content}
              onChange={(e) => setContent(e.target.value)}
              onBlur={saveContent}
              placeholder="Add a description…"
            />
          </div>

          <div className="space-y-2">
            <span className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
              Labels
            </span>
            <div className="flex flex-wrap items-center gap-1">
              {data.labels.map((label) => (
                <Badge
                  key={label.id}
                  variant="outline"
                  className="gap-1"
                  style={label.color ? { borderColor: label.color, color: label.color } : undefined}
                >
                  {label.name}
                  <button
                    type="button"
                    aria-label={'Remove ' + label.name}
                    onClick={() => removeLabel.mutate({ issueId, labelId: label.id })}
                  >
                    <X className="h-3 w-3" />
                  </button>
                </Badge>
              ))}
              <Popover
                open={labelOpen}
                onOpenChange={setLabelOpen}
                trigger={
                  <Button type="button" size="sm" variant="outline" onClick={() => setLabelOpen((o) => !o)}>
                    <Plus className="h-3 w-3" />
                    Label
                  </Button>
                }
              >
                {availableLabels.length === 0 ? (
                  <p className="px-2 py-1 text-xs text-muted-foreground">No labels available</p>
                ) : (
                  availableLabels.map((label) => (
                    <button
                      key={label.id}
                      type="button"
                      className="flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-left text-sm hover:bg-muted"
                      onClick={() => {
                        addLabel.mutate({ issueId, labelId: label.id })
                        setLabelOpen(false)
                      }}
                    >
                      <span
                        className="h-2.5 w-2.5 rounded-full"
                        style={{ background: label.color || 'var(--color-muted-foreground)' }}
                      />
                      {label.name}
                    </button>
                  ))
                )}
              </Popover>
            </div>
          </div>

          <div className="space-y-2">
            <span className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
              Assignee
            </span>
            <div className="flex items-center gap-2">
              {assignee ? (
                <span className="flex items-center gap-2 text-sm">
                  <Avatar name={assignee.name || assignee.email} size={24} />
                  {assignee.name || assignee.email}
                </span>
              ) : (
                <span className="text-sm text-muted-foreground">Unassigned</span>
              )}
              <Popover
                open={assigneeOpen}
                onOpenChange={setAssigneeOpen}
                trigger={
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    onClick={() => setAssigneeOpen((o) => !o)}
                  >
                    Change
                  </Button>
                }
              >
                <button
                  type="button"
                  className="flex w-full items-center rounded-sm px-2 py-1.5 text-left text-sm text-muted-foreground hover:bg-muted"
                  onClick={() => {
                    assignIssue.mutate({ issueId, memberId: null })
                    setAssigneeOpen(false)
                  }}
                >
                  Unassign
                </button>
                {(membersQuery.data?.members ?? []).map((member) => (
                  <button
                    key={member.memberId}
                    type="button"
                    className="flex w-full items-center gap-2 rounded-sm px-2 py-1.5 text-left text-sm hover:bg-muted"
                    onClick={() => {
                      assignIssue.mutate({ issueId, memberId: member.memberId })
                      setAssigneeOpen(false)
                    }}
                  >
                    <Avatar name={member.name || member.email} size={20} />
                    {member.name || member.email}
                  </button>
                ))}
              </Popover>
            </div>
          </div>

          <div className="space-y-3">
            <span className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
              Comments
            </span>
            <ul className="space-y-3">
              {data.comments.map((c) => (
                <li key={c.id} className="flex gap-2">
                  <Avatar name={c.authorId} size={24} />
                  <p className="text-sm text-foreground">{c.content}</p>
                </li>
              ))}
            </ul>
            <form className="space-y-2" onSubmit={onAddComment}>
              <Textarea
                value={comment}
                onChange={(e) => setComment(e.target.value)}
                placeholder="Write a comment…"
              />
              <div className="flex justify-end">
                <Button type="submit" size="sm" disabled={createComment.isPending || !comment.trim()}>
                  {createComment.isPending ? <Spinner /> : 'Comment'}
                </Button>
              </div>
            </form>
          </div>

          {mutationError ? (
            <p className="text-sm text-destructive">{mutationError.message}</p>
          ) : null}
        </div>
      )}
    </Modal>
  )
}
