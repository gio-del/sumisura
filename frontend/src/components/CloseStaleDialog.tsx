import { useState } from 'react'
import type { JobListingSummaryWithApplication } from '@/api/types'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { jobListingHeading } from '@/lib/utils'

function sinceLabel(statusUpdatedAt?: string): string {
  const at = statusUpdatedAt ? new Date(statusUpdatedAt) : null
  if (!at || Number.isNaN(at.getTime())) return 'Status change date unknown'
  return `Sent ${at.toLocaleDateString()}`
}

/**
 * CloseStaleDialog is the bulk "close the Applications nobody answered"
 * action (issue #348): it previews the stale Applications still at Sent, all
 * ticked, and on confirm hands the ticked ones to onConfirm, which moves them
 * to Withdrawn with the close reason "no response". Nothing is sent to anyone.
 * Which Applications are stale is the backend's call (the isStale it
 * computed), so this never decides staleness itself.
 */
export default function CloseStaleDialog({
  candidates,
  busy,
  onConfirm,
}: {
  candidates: JobListingSummaryWithApplication[]
  busy: boolean
  onConfirm: (items: JobListingSummaryWithApplication[]) => void
}) {
  const [open, setOpen] = useState(false)
  // unticked holds what the user deselected, so a candidate is ticked by
  // default, including one that appears after the dialog was opened.
  const [unticked, setUnticked] = useState<Set<string>>(new Set())

  if (candidates.length === 0) return null

  const chosen = candidates.filter((c) => !unticked.has(c.application.id))

  function toggle(id: string) {
    setUnticked((prev) => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      return next
    })
  }

  return (
    <AlertDialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next)
        if (next) setUnticked(new Set())
      }}
    >
      <AlertDialogTrigger asChild>
        <Button type="button" variant="outline" disabled={busy}>
          Close stale Applications ({candidates.length})
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Close the Applications with no response?</AlertDialogTitle>
          <AlertDialogDescription>
            These are Sent and stale. The ticked ones move to Withdrawn with the close reason “No response”; their
            history is kept and you can Reopen one later. Nothing is sent to anyone.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <ul className="flex max-h-72 flex-col gap-2 overflow-y-auto">
          {candidates.map(({ jobListing, application }) => (
            <li key={application.id}>
              <label className="flex items-start gap-2 text-sm">
                <Checkbox
                  className="mt-0.5"
                  checked={!unticked.has(application.id)}
                  onCheckedChange={() => toggle(application.id)}
                />
                <span>
                  <span className="font-medium">{jobListingHeading(jobListing)}</span>
                  <span className="block text-muted-foreground">{sinceLabel(application.statusUpdatedAt)}</span>
                </span>
              </label>
            </li>
          ))}
        </ul>
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <AlertDialogAction
            disabled={chosen.length === 0}
            onClick={(e) => {
              e.preventDefault()
              setOpen(false)
              onConfirm(chosen)
            }}
          >
            Close {chosen.length} as no response
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  )
}
