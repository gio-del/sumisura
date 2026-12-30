import { useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { addTrackedBoard, duplicatePosting, listAtsListings, listTrackedBoards, removeTrackedBoard, saveJobListing } from '@/api/client'
import type { AtsListing, AtsProvider, SaveConflict, SaveJobListingResult, TrackedBoard } from '@/api/types'
import DuplicatePostingAlert from '@/components/DuplicatePostingAlert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Field, FieldGroup, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'

const providerLabel: Record<AtsProvider, string> = {
  greenhouse: 'Greenhouse',
  lever: 'Lever',
  ashby: 'Ashby',
}

function titleCase(slug: string): string {
  return slug
    .split(/[-_]/)
    .filter(Boolean)
    .map((word) => word[0].toUpperCase() + word.slice(1))
    .join(' ')
}

export default function AtsBrowsePage() {
  const [provider, setProvider] = useState<AtsProvider>('greenhouse')
  const [boardSlug, setBoardSlug] = useState('')
  // The roles on screen together with the board they came from: the form can
  // be edited after a fetch, so saving must never read the board from it.
  const [fetched, setFetched] = useState<{ provider: AtsProvider; slug: string; listings: AtsListing[] } | null>(null)
  // Numbers each fetch, so an answer that is no longer the latest is dropped.
  const latestFetch = useRef(0)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)
  const [savingUrl, setSavingUrl] = useState<string | null>(null)
  const [saveError, setSaveError] = useState<string | null>(null)
  // A board posting already tracked is refused, not saved twice (issue
  // #206) — the same refusal the manual form and the extension get.
  const [duplicate, setDuplicate] = useState<SaveConflict | null>(null)
  const [savedByUrl, setSavedByUrl] = useState<Record<string, SaveJobListingResult>>({})
  const [trackedBoards, setTrackedBoards] = useState<TrackedBoard[]>([])
  const [trackingBusy, setTrackingBusy] = useState(false)

  useEffect(() => {
    listTrackedBoards()
      .then(setTrackedBoards)
      .catch(() => {})
  }, [])

  const currentTracked = trackedBoards.find((b) => b.provider === provider && b.slug === boardSlug.trim())

  const listings = fetched?.listings

  async function fetchListings(p: AtsProvider, slug: string) {
    const request = ++latestFetch.current
    setError(null)
    setFetched(null)
    setLoading(true)
    try {
      const result = await listAtsListings(p, slug)
      if (request === latestFetch.current) setFetched({ provider: p, slug, listings: result })
      // Fetching updates the board's seen-state server-side (story 3), so
      // refresh the tracked-board badges to reflect the now-reset count.
      listTrackedBoards()
        .then(setTrackedBoards)
        .catch(() => {})
    } catch (err) {
      if (request === latestFetch.current) setError(err instanceof Error ? err.message : String(err))
    } finally {
      if (request === latestFetch.current) setLoading(false)
    }
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    await fetchListings(provider, boardSlug.trim())
  }

  function handleTrackedBoardClick(board: TrackedBoard) {
    setProvider(board.provider)
    setBoardSlug(board.slug)
    fetchListings(board.provider, board.slug)
  }

  async function handleToggleTracked() {
    const slug = boardSlug.trim()
    if (!slug) return
    setTrackingBusy(true)
    try {
      if (currentTracked) {
        await removeTrackedBoard(currentTracked.id)
        setTrackedBoards((prev) => prev.filter((b) => b.id !== currentTracked.id))
      } else {
        const board = await addTrackedBoard({ provider, slug, label: titleCase(slug) })
        // A board tracked just now has seen nothing yet, so nothing is new.
        setTrackedBoards((prev) => [...prev.filter((b) => b.id !== board.id), { ...board, newCount: 0 }])
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    } finally {
      setTrackingBusy(false)
    }
  }

  async function handleSave(listing: AtsListing) {
    if (!fetched) return
    setSaveError(null)
    setDuplicate(null)
    setSavingUrl(listing.url)
    try {
      const result = await saveJobListing({
        title: listing.title,
        company: titleCase(fetched.slug),
        url: listing.url,
        jobDescription: listing.description,
        logoUrl: listing.logoUrl,
      })
      setSavedByUrl((prev) => ({ ...prev, [listing.url]: result }))
    } catch (err) {
      const refused = duplicatePosting(err)
      if (refused) setDuplicate(refused)
      else setSaveError(err instanceof Error ? err.message : String(err))
    } finally {
      setSavingUrl(null)
    }
  }

  return (
    <>
      <h1>Browse ATS Job Boards</h1>

      {trackedBoards.length > 0 && (
        <div className="mb-4 flex flex-wrap items-center gap-2">
          <span className="text-sm text-muted-foreground">Tracked:</span>
          {trackedBoards.map((board) => (
            <Tooltip key={board.id}>
              <TooltipTrigger asChild>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  // A long board name wraps, so its mark never leaves the screen.
                  className="h-auto min-h-11 max-w-full shrink flex-wrap py-1 whitespace-normal [overflow-wrap:anywhere]"
                  onClick={() => handleTrackedBoardClick(board)}
                >
                  {board.label || board.slug} <span className="text-muted-foreground">({providerLabel[board.provider]})</span>
                  {board.error && (
                    <Badge variant="destructive" className="ml-1">
                      could not check
                    </Badge>
                  )}
                  {board.newCount > 0 && (
                    <Badge variant="default" className="ml-1">
                      {board.newCount} new
                    </Badge>
                  )}
                </Button>
              </TooltipTrigger>
              <TooltipContent className="max-w-xs break-words">
                {board.error
                  ? `Could not check: ${board.error}`
                  : board.newCount > 0
                  ? `${board.newCount} new listing${board.newCount === 1 ? '' : 's'} since last check`
                  : 'Load open roles from this tracked board'}
              </TooltipContent>
            </Tooltip>
          ))}
        </div>
      )}

      <form onSubmit={handleSubmit} className="flex flex-wrap items-end gap-3">
        <FieldGroup className="flex-col gap-3 sm:flex-row sm:flex-wrap">
          <Field>
            <FieldLabel htmlFor="ats-provider">Provider</FieldLabel>
            <Select value={provider} onValueChange={(value) => setProvider(value as AtsProvider)}>
              <SelectTrigger id="ats-provider" className="w-40">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {Object.entries(providerLabel).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <Field>
            <FieldLabel htmlFor="board-slug">Board slug</FieldLabel>
            <Input
              id="board-slug"
              value={boardSlug}
              onChange={(e) => setBoardSlug(e.target.value)}
              placeholder="e.g. acme"
              required
            />
          </Field>
        </FieldGroup>
        <Button type="submit" disabled={loading || !boardSlug.trim()}>
          {loading ? 'Fetching…' : 'Fetch open roles'}
        </Button>
        <Button
          type="button"
          variant="outline"
          disabled={trackingBusy || !boardSlug.trim()}
          onClick={handleToggleTracked}
        >
          {currentTracked ? 'Untrack this board' : 'Track this board'}
        </Button>
      </form>

      {error && (
        <p role="alert" className="mt-4 font-medium text-destructive">
          {error}
        </p>
      )}
      {saveError && (
        <p role="alert" className="mt-4 font-medium text-destructive">
          {saveError}
        </p>
      )}
      {duplicate && <DuplicatePostingAlert conflict={duplicate} />}

      {listings && listings.length === 0 && <p className="mt-4">No open roles found on this board.</p>}

      {listings && listings.length > 0 && (
        <ul className="mt-6 flex flex-col gap-3">
          {listings.map((listing) => {
            const alreadySaved = listing.alreadySaved || Boolean(savedByUrl[listing.url])
            return (
              <li
                key={listing.url}
                className={`rounded-xl border px-4 py-3 ${
                  listing.new && !alreadySaved ? 'border-primary bg-primary/5' : 'border-border bg-card'
                }`}
              >
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <strong className="min-w-0 break-words font-semibold">
                    {listing.title}
                    {listing.new && !alreadySaved && (
                      <Badge variant="default" className="ml-2 align-middle">
                        New
                      </Badge>
                    )}
                  </strong>
                  {alreadySaved ? (
                    <Badge variant="secondary">
                      <Link to="/jobs" className="no-underline hover:underline">
                        Already saved — view in Job Listings
                      </Link>
                    </Badge>
                  ) : (
                    <Button size="sm" onClick={() => handleSave(listing)} disabled={savingUrl === listing.url}>
                      {savingUrl === listing.url ? 'Saving…' : 'Save as Job Listing'}
                    </Button>
                  )}
                </div>
                <p className="mb-0 text-sm text-muted-foreground">
                  {listing.location}
                  {' · '}
                  <a href={listing.url} target="_blank" rel="noreferrer">
                    View posting
                  </a>
                </p>
              </li>
            )
          })}
        </ul>
      )}
    </>
  )
}
