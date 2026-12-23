import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import BulletDiff from '@/components/BulletDiff'
import ParsabilityBadge from '@/components/ParsabilityBadge'
import RALBadge from '@/components/RALBadge'
import SnippetForm from '@/components/SnippetForm'
import {
  atsReportPath,
  createGeneration,
  listGenerations,
  generationFileUrl,
  getJobListing,
  getProfile,
  listEntries,
  previewGeneration,
  recordApplicationGeneration,
  renderGeneration,
} from '@/api/client'
import type {
  CleanupKind,
  CleanupResult,
  Entry,
  GenerateResult,
  GenerationUsage,
  GroundednessFlag,
  GroundednessResult,
  JobTermCheck,
  JobListing,
  IndexedGeneration,
  Profile,
  RALRange,
  RenderResult,
  SelectedBullet,
  SelectedEntry,
} from '@/api/types'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Field, FieldDescription, FieldGroup, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'
import { cn, jobListingHeading } from '@/lib/utils'

const SLUG_RE = /^[a-z0-9]+(-[a-z0-9]+)*$/

// titlesOf is a profile title followed by its options, the only values the
// backend accepts for it (issue #238).
function titlesOf(title: string | undefined, options: string[] | undefined): string[] {
  return [title ?? '', ...(options ?? [])].filter((t, i, all) => t !== '' && all.indexOf(t) === i)
}

// TitleChoice shows one chosen title; with other listed titles to switch to
// it is a select, never a free text box.
function TitleChoice({
  id,
  label,
  value,
  options,
  onChange,
}: {
  id: string
  label: string
  value: string
  options: string[]
  onChange: (next: string) => void
}) {
  const choices = options.includes(value) ? options : [value, ...options]
  return (
    <Field className="max-w-72">
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      {choices.length > 1 ? (
        <Select value={value} onValueChange={onChange}>
          <SelectTrigger id={id} size="sm">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {choices.map((t) => (
              <SelectItem key={t} value={t}>
                {t}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      ) : (
        <p id={id}>{value}</p>
      )}
    </Field>
  )
}

// Matches backend/internal/generation.SupportedLanguages (issue #41's PRD).
const LANGUAGE_LABELS: Record<string, string> = { en: 'English', it: 'Italian' }

interface EditableBullet extends SelectedBullet {
  included: boolean
}

interface EditableEntry {
  entryId: string
  reason: string
  included: boolean
  bullets: EditableBullet[]
  tags?: string[]
  // Added by the owner from the Entries Selection left out (issue #319).
  added?: boolean
}

// MAX_BULLETS_ONE_PAGE is a rough count past which a CV rarely stays on one
// page; it only drives a warning, the page-count check stays the real verdict.
const MAX_BULLETS_ONE_PAGE = 14
// MAX_ENTRY_TAGS mirrors generation.MaxEntryTags.
const MAX_ENTRY_TAGS = 10

// addedEntry is an Entry Selection left out, taken verbatim: original bullets
// (so grounded by definition) and its first tags for the Tag Row.
function addedEntry(entry: Entry): EditableEntry {
  return {
    entryId: entry.id,
    reason: 'Added by you from your Master Data, bullets unchanged.',
    included: true,
    added: true,
    bullets: (entry.bullets ?? []).map((b, i) => ({ sourceIndex: i, source: b, rewritten: b, included: true })),
    tags: entry.tags.slice(0, MAX_ENTRY_TAGS),
  }
}

function toEditable(entries: SelectedEntry[]): EditableEntry[] {
  return entries.map((e) => ({
    entryId: e.entryId,
    reason: e.reason,
    included: true,
    bullets: e.bullets.map((b) => ({ ...b, included: true })),
    tags: e.tags,
  }))
}

function bulletFlags(groundedness: GroundednessResult | null, entryId: string, sourceIndex: number): GroundednessFlag[] {
  return groundedness?.bullets?.find((b) => b.entryId === entryId && b.sourceIndex === sourceIndex)?.flags ?? []
}

const GROUNDEDNESS_REASON_LABEL: Record<GroundednessFlag['reason'], string> = {
  'no-source-match': 'no matching source bullet found',
  'numeric-mismatch': 'contains a number/detail not present in source',
  'unsupported-term': 'names something not in your Entries, Snippets or profile',
}

const CLEANUP_KIND_LABEL: Record<CleanupKind, string> = {
  bullets: 'Bullets',
  aboutMe: 'About me',
  coverLetter: 'Cover letter',
}

const formatScore = (score: number | null) => (score === null ? 'n/a' : score.toFixed(2))

// CleanupSummary shows what the prose clean-up pass did (issue #231). It is
// information only: an unavailable pass says so and the Generation goes on.
function CleanupSummary({ cleanup }: { cleanup: CleanupResult }) {
  if (!cleanup.available) {
    return (
      <p className="mb-4 text-sm text-muted-foreground">
        Text clean-up not available{cleanup.reason ? `: ${cleanup.reason}` : ''}.
      </p>
    )
  }
  return (
    <div className="mb-4 rounded-xl border border-border bg-card p-5" aria-label="Text clean-up">
      <h3>Text clean-up</h3>
      <ul className="text-sm">
        {cleanup.texts.map((text) => (
          <li key={text.kind}>
            <strong>{CLEANUP_KIND_LABEL[text.kind]}</strong>: score {formatScore(text.scoreBefore)} before,{' '}
            {formatScore(text.scoreAfter)} after, tier {text.tier}, {text.charsChanged} character
            {text.charsChanged === 1 ? '' : 's'} changed
          </li>
        ))}
      </ul>
    </div>
  )
}

function GroundednessBadge({ flags }: { flags: (GroundednessFlag & { term?: string })[] }) {
  if (flags.length === 0) return null
  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <span className="ml-2 cursor-help rounded-full border border-amber-500/50 bg-amber-500/10 px-2 py-0.5 text-xs font-medium text-amber-700 dark:text-amber-400">
          {flags.length} flagged
        </span>
      </TooltipTrigger>
      <TooltipContent>
        <ul className="list-disc pl-4">
          {flags.map((flag, i) => (
            <li key={i}>
              "{flag.sentence}" — {GROUNDEDNESS_REASON_LABEL[flag.reason]}
              {flag.term ? `: ${flag.term}` : ''}
            </li>
          ))}
        </ul>
      </TooltipContent>
    </Tooltip>
  )
}

function entryLabel(entry: Entry | undefined, entryId: string): string {
  if (!entry) return entryId
  if (entry.type === 'experience') {
    return entry.client ? `${entry.employer} — ${entry.client}` : (entry.employer ?? entryId)
  }
  return entry.name ?? entryId
}

export default function GenerationPage() {
  const { id: jobListingId } = useParams<{ id?: string }>()
  const [jobListing, setJobListing] = useState<JobListing | null>(null)
  const [entriesById, setEntriesById] = useState<Map<string, Entry>>(new Map())
  const [jobDescription, setJobDescription] = useState('')
  const [jobDescriptionUrl, setJobDescriptionUrl] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [mode, setMode] = useState<'default' | 'tailored' | null>(null)
  const [editable, setEditable] = useState<EditableEntry[] | null>(null)
  const [coverLetter, setCoverLetter] = useState<string | null>(null)
  // The Cover Letter paragraph being saved as a Snippet, and the id of the
  // Snippet it became (shown as confirmation).
  const [snippetDraft, setSnippetDraft] = useState<string | null>(null)
  const [savedSnippetId, setSavedSnippetId] = useState<string | null>(null)
  const [summary, setSummary] = useState<string | null>(null)
  const [headline, setHeadline] = useState<string | null>(null)
  const [employerRoles, setEmployerRoles] = useState<Record<string, string>>({})
  const [profile, setProfile] = useState<Profile | null>(null)
  const [coverLetterSnippetIds, setCoverLetterSnippetIds] = useState<string[] | undefined>(undefined)
  const [ral, setRal] = useState<RALRange | null>(null)
  const [usage, setUsage] = useState<GenerationUsage | null>(null)
  const [language, setLanguage] = useState<string | null>(null)
  const [languageChanging, setLanguageChanging] = useState(false)
  const [groundedness, setGroundedness] = useState<GroundednessResult | null>(null)
  const [jobTerms, setJobTerms] = useState<JobTermCheck | null>(null)
  const [cleanup, setCleanup] = useState<CleanupResult | null>(null)
  const [slug, setSlug] = useState(jobListingId ?? 'default')
  const [rendering, setRendering] = useState(false)
  const [renderError, setRenderError] = useState<string | null>(null)
  const [render, setRender] = useState<RenderResult | null>(null)
  const [linkError, setLinkError] = useState<string | null>(null)
  const [previewResult, setPreviewResult] = useState<GenerateResult | null>(null)
  const [previewLoading, setPreviewLoading] = useState(false)
  const [previewError, setPreviewError] = useState<string | null>(null)
  const [approved, setApproved] = useState<IndexedGeneration[]>([])
  const [basedOn, setBasedOn] = useState('')

  useEffect(() => {
    listEntries()
      .then((entries) => setEntriesById(new Map(entries.map((e) => [e.id, e]))))
      .catch(() => {
        // Labels fall back to raw entryIds if Master Data can't be loaded.
      })
  }, [])

  useEffect(() => {
    // Only Generations recorded against an Application are approved ones.
    listGenerations()
      .then((all) => setApproved(all.filter((g) => g.recorded)))
      .catch(() => {
        // No menu if the index can't be read; a Generation starts from scratch.
      })
  }, [])

  useEffect(() => {
    if (!jobListingId) return
    getJobListing(jobListingId)
      .then(({ jobListing: listing }) => {
        setJobListing(listing)
        setJobDescription(listing.jobDescription)
      })
      .catch((err) => setError(err instanceof Error ? err.message : String(err)))
  }, [jobListingId])

  async function handleStart(languageOverride?: string) {
    setError(null)
    setLoading(true)
    setRender(null)
    setRenderError(null)
    setPreviewResult(null)
    try {
      const result = await createGeneration({
        jobDescription: jobDescription.trim() || undefined,
        jobDescriptionUrl: jobDescriptionUrl.trim() || undefined,
        languageOverride,
        basedOn: basedOn || undefined,
      })
      setMode(result.mode)
      setEditable(toEditable(result.selection.entries))
      setSummary(result.selection.summary ?? null)
      setHeadline(result.selection.headline ?? null)
      setEmployerRoles(Object.fromEntries((result.selection.employerRoles ?? []).map((r) => [r.employer, r.role])))
      if (result.selection.headline || result.selection.employerRoles) {
        // The other listed titles, for the switches below; without them the
        // chosen ones just show as text.
        getProfile()
          .then(setProfile)
          .catch(() => setProfile(null))
      }
      setCoverLetter(result.coverLetter?.body ?? null)
      setCoverLetterSnippetIds(result.coverLetter?.sourceSnippetIds)
      setRal(result.ral ?? null)
      setUsage(result.usage ?? null)
      setLanguage(result.language)
      setGroundedness(result.groundedness ?? null)
      setJobTerms(result.jobTerms ?? null)
      setCleanup(result.cleanup ?? null)
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err))
    } finally {
      setLoading(false)
    }
  }

  async function handlePreview() {
    setPreviewError(null)
    setPreviewLoading(true)
    setPreviewResult(null)
    try {
      const result = await previewGeneration({
        jobDescription: jobDescription.trim() || undefined,
        jobDescriptionUrl: jobDescriptionUrl.trim() || undefined,
      })
      setPreviewResult(result)
    } catch (err) {
      setPreviewError(err instanceof Error ? err.message : String(err))
    } finally {
      setPreviewLoading(false)
    }
  }

  // Re-runs Selection+Rewrite (and the Cover Letter, if any) in the
  // corrected language rather than translating the already-generated text
  // in place, so phrasing stays natural (issue #41's PRD, stories 4-5).
  async function handleLanguageChange(next: string) {
    setLanguageChanging(true)
    try {
      await handleStart(next)
    } finally {
      setLanguageChanging(false)
    }
  }

  function updateBullet(entryId: string, sourceIndex: number, rewritten: string) {
    setEditable((prev) =>
      prev
        ? prev.map((e) =>
            e.entryId !== entryId
              ? e
              : { ...e, bullets: e.bullets.map((b) => (b.sourceIndex === sourceIndex ? { ...b, rewritten } : b)) },
          )
        : prev,
    )
  }

  function toggleBullet(entryId: string, sourceIndex: number) {
    setEditable((prev) =>
      prev
        ? prev.map((e) =>
            e.entryId !== entryId
              ? e
              : {
                  ...e,
                  bullets: e.bullets.map((b) =>
                    b.sourceIndex === sourceIndex ? { ...b, included: !b.included } : b,
                  ),
                }
          )
        : prev,
    )
  }

  function toggleEntry(entryId: string) {
    setEditable((prev) =>
      prev ? prev.map((e) => (e.entryId !== entryId ? e : { ...e, included: !e.included })) : prev,
    )
  }

  function addEntry(entry: Entry) {
    setEditable((prev) => (prev && !prev.some((e) => e.entryId === entry.id) ? [...prev, addedEntry(entry)] : prev))
  }

  function removeAddedEntry(entryId: string) {
    setEditable((prev) => (prev ? prev.filter((e) => e.entryId !== entryId) : prev))
  }

  async function handleRender() {
    if (!editable) return
    if (!SLUG_RE.test(slug)) {
      setRenderError('Name must be lowercase kebab-case, e.g. "acme-corp".')
      return
    }

    const selection: SelectedEntry[] = editable
      .filter((e) => e.included)
      .map((e) => ({
        entryId: e.entryId,
        reason: e.reason,
        bullets: e.bullets
          .filter((b) => b.included)
          .map((b) => ({ sourceIndex: b.sourceIndex, source: b.source, rewritten: b.rewritten })),
        tags: e.tags,
      }))
      .filter((e) => e.bullets.length > 0)

    setRenderError(null)
    setLinkError(null)
    setRendering(true)
    try {
      const result = await renderGeneration({
        slug,
        selection: {
          entries: selection,
          summary: summary ?? undefined,
          headline: headline ?? undefined,
          employerRoles:
            Object.keys(employerRoles).length > 0
              ? Object.entries(employerRoles).map(([employer, role]) => ({ employer, role }))
              : undefined,
        },
        coverLetter: coverLetter !== null ? { body: coverLetter } : undefined,
        language: language ?? undefined,
        jobDescription: jobDescription.trim() || undefined,
      })
      setRender(result)

      if (jobListingId) {
        try {
          await recordApplicationGeneration(jobListingId, {
            slug: result.slug,
            cvPath: result.cvPath,
            coverLetterPath: result.coverLetterPath,
            sourceSnippetIds: result.coverLetterPath ? coverLetterSnippetIds : undefined,
            usage: usage ?? undefined,
            language: language ?? undefined,
            groundedness: groundedness ?? undefined,
            atsReports: result.atsReports,
            entryIds: selection.map((e) => e.entryId),
          })
        } catch (err) {
          setLinkError(err instanceof Error ? err.message : String(err))
        }
      }
    } catch (err) {
      setRenderError(err instanceof Error ? err.message : String(err))
    } finally {
      setRendering(false)
    }
  }

  const chosenIds = new Set((editable ?? []).map((e) => e.entryId))
  const otherEntries = [...entriesById.values()].filter((e) => !chosenIds.has(e.id) && (e.bullets ?? []).length > 0)
  const includedBullets = (editable ?? [])
    .filter((e) => e.included)
    .reduce((n, e) => n + e.bullets.filter((b) => b.included).length, 0)

  return (
    <>
      <h1>{jobListing ? `Generate a Tailored CV for ${jobListingHeading(jobListing)}` : 'Generate a Tailored CV'}</h1>

      <section>
        <FieldGroup>
          <Field>
            <FieldLabel htmlFor="job-description">Job Description (paste text)</FieldLabel>
            <Textarea
              id="job-description"
              rows={6}
              value={jobDescription}
              onChange={(e) => setJobDescription(e.target.value)}
              placeholder="Paste the job description here…"
            />
          </Field>
          <Field>
            <FieldLabel htmlFor="job-description-url">…or a URL to fetch it from</FieldLabel>
            <Input
              id="job-description-url"
              type="url"
              value={jobDescriptionUrl}
              onChange={(e) => setJobDescriptionUrl(e.target.value)}
              placeholder="https://…"
            />
          </Field>
        </FieldGroup>
        {approved.length > 0 && (
          <Field className="mt-4">
            <FieldLabel htmlFor="based-on">Start from a previous Generation</FieldLabel>
            <select
              id="based-on"
              className="w-full rounded-md border border-input bg-background px-2 py-1 text-sm"
              value={basedOn}
              onChange={(e) => setBasedOn(e.target.value)}
            >
              <option value="">None (from scratch)</option>
              {approved.map((g) => (
                <option key={g.slug} value={g.slug}>
                  {[g.company, g.jobTitle].filter(Boolean).join(' — ') || g.slug} ({g.createdAt.slice(0, 10)})
                </option>
              ))}
            </select>
            <p className="text-sm text-muted-foreground">
              Selection and Rewrite use its approved Entries and bullets as a suggestion. Groundedness and Text
              Review apply as always.
            </p>
          </Field>
        )}
        <p>Leave both blank to run Default Mode (a general-purpose CV from your most representative Entries).</p>
        <div className="mt-6 flex gap-3">
          <Button onClick={() => handleStart()} disabled={loading}>
            {loading ? 'Generating…' : 'Start Generation'}
          </Button>
          <Button variant="outline" onClick={handlePreview} disabled={previewLoading}>
            {previewLoading ? 'Previewing…' : 'Preview Selection'}
          </Button>
        </div>
      </section>

      {error && (
        <p role="alert" className="font-medium text-destructive">
          {error}
        </p>
      )}

      {previewError && (
        <p role="alert" className="font-medium text-destructive">
          {previewError}
        </p>
      )}

      {previewResult && (
        <section className="rounded-xl border-2 border-dashed border-primary/50 bg-primary/5 p-5">
          <h2 className="flex items-center gap-2">
            Selection Preview
            <span className="rounded-full bg-primary/15 px-2 py-0.5 text-xs font-semibold uppercase tracking-wide text-primary">
              Preview only — nothing saved
            </span>
          </h2>
          <p className="text-muted-foreground">
            A cheap, read-only look at which Entries and bullets Selection would pick — no Rewrite, no Cover
            Letter, no RAL Range, and nothing recorded against this Application. Start a real Generation above
            to act on it.
          </p>
          {previewResult.selection.entries.map((entry) => {
            const label = entryLabel(entriesById.get(entry.entryId), entry.entryId)
            return (
              <div key={entry.entryId} className="mt-4 rounded-lg border border-border bg-card p-4">
                <h3 className="mb-0">{label}</h3>
                <p className="mt-1 text-muted-foreground italic">{entry.reason}</p>
                <ul className="mt-2 flex flex-col gap-1">
                  {entry.bullets.map((bullet) => (
                    <li key={bullet.sourceIndex} className="border-t border-border pt-1 first:border-t-0 first:pt-0">
                      {bullet.source}
                    </li>
                  ))}
                </ul>
              </div>
            )
          })}
        </section>
      )}

      {editable && (
        <section>
          <h2>Text Review {mode === 'default' && '(Default Mode)'}</h2>
          <p>Review Selection and Rewrite before anything is rendered. Edit any bullet, or exclude one entirely.</p>

          {ral && <RALBadge ral={ral} />}
          {usage && usage.estimatedCostUsd > 0 && (
            <p className="text-sm text-muted-foreground">
              Estimated Claude API cost for this Generation: ${usage.estimatedCostUsd.toFixed(4)} (
              {usage.inputTokens + usage.outputTokens} tokens
              {usage.webSearchUses ? `, ${usage.webSearchUses} web search${usage.webSearchUses === 1 ? '' : 'es'}` : ''}
              )
            </p>
          )}

          {language && (
            <Field className="mb-4 max-w-64">
              <FieldLabel htmlFor="generation-language">Language</FieldLabel>
              <Select value={language} onValueChange={handleLanguageChange} disabled={languageChanging || loading}>
                <SelectTrigger id="generation-language" size="sm">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {Object.entries(LANGUAGE_LABELS).map(([code, label]) => (
                    <SelectItem key={code} value={code}>
                      {label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <FieldDescription>
                {languageChanging
                  ? 'Regenerating Selection and Rewrite in the new language…'
                  : 'Correct this if the detected language is wrong — Selection and Rewrite re-run in the chosen language.'}
              </FieldDescription>
            </Field>
          )}

          {(headline !== null || Object.keys(employerRoles).length > 0) && (
            <div className="mb-4 rounded-xl border border-border bg-card p-5">
              <h3>Titles</h3>
              <FieldGroup>
                {headline !== null && (
                  <TitleChoice
                    id="generation-headline"
                    label="Headline"
                    value={headline}
                    options={titlesOf(profile?.headline, profile?.headlineOptions)}
                    onChange={setHeadline}
                  />
                )}
                {Object.entries(employerRoles).map(([employer, role]) => {
                  const listed = profile?.employers?.find((e) => e.employer === employer)
                  return (
                    <TitleChoice
                      key={employer}
                      id={`generation-role-${employer}`}
                      label={`Role at ${listed?.display || employer}`}
                      value={role}
                      options={titlesOf(listed?.role, listed?.roleOptions)}
                      onChange={(next) => setEmployerRoles((prev) => ({ ...prev, [employer]: next }))}
                    />
                  )
                })}
              </FieldGroup>
            </div>
          )}

          {cleanup && <CleanupSummary cleanup={cleanup} />}

          {(jobTerms?.missing ?? []).length > 0 && (
            <div className="mb-4 rounded-xl border border-border bg-card p-5">
              <h3>Job Description terms not in the CV</h3>
              <p className="text-sm text-muted-foreground">
                These terms recur in the Job Description but appear in neither the CV nor the Cover Letter. Informational
                only; where an Entry Selection left out contains one, add it from Other Entries below.
              </p>
              <ul className="mt-3 flex flex-col gap-1 text-sm" aria-label="Job Description terms not in the CV">
                {(jobTerms?.missing ?? []).map((m) => (
                  <li key={m.term}>
                    <span className="font-medium">{m.term}</span> ({m.count}×)
                    {(m.entryIds ?? []).length > 0 &&
                      ` — in ${(m.entryIds ?? []).map((id) => entryLabel(entriesById.get(id), id)).join(', ')}, not selected`}
                  </li>
                ))}
              </ul>
            </div>
          )}

          {summary !== null && (
            <div className="mb-4 rounded-xl border border-border bg-card p-5">
              <h3>
                About me
                <GroundednessBadge flags={groundedness?.summary ?? []} />
              </h3>
              <Textarea aria-label="About me" rows={5} value={summary} onChange={(e) => setSummary(e.target.value)} />
            </div>
          )}

          {editable.map((entry) => {
            const label = entryLabel(entriesById.get(entry.entryId), entry.entryId)
            return (
              <div key={entry.entryId} className="mb-4 rounded-xl border border-border bg-card p-5">
                <h3 className="mb-0">
                  <label className="flex items-center gap-2 font-semibold">
                    <Checkbox checked={entry.included} onCheckedChange={() => toggleEntry(entry.entryId)} />
                    {label}
                  </label>
                </h3>
                {entry.added && (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    className="mt-2"
                    onClick={() => removeAddedEntry(entry.entryId)}
                  >
                    Remove {label}
                  </Button>
                )}
                <p className="mt-2 text-muted-foreground italic">{entry.reason}</p>
                {entry.included && entry.tags && entry.tags.length > 0 && (
                  <p className="mt-2 flex flex-wrap gap-1" aria-label="Tags">
                    {entry.tags.map((tag) => (
                      <span key={tag} className="rounded-md border border-border px-1.5 py-0.5 text-xs text-muted-foreground">
                        {tag}
                      </span>
                    ))}
                  </p>
                )}
                {entry.included && (
                  <ul className="mt-3 flex flex-col gap-3">
                    {entry.bullets.map((bullet) => (
                      <li
                        key={bullet.sourceIndex}
                        className={cn(
                          'border-t border-border pt-2 first:border-t-0 first:pt-0',
                          !bullet.included && 'opacity-50',
                        )}
                      >
                        <label className="flex items-start gap-2">
                          <Checkbox
                            className="mt-0.5"
                            checked={bullet.included}
                            onCheckedChange={() => toggleBullet(entry.entryId, bullet.sourceIndex)}
                          />
                          <span className={cn(bullet.included ? '' : 'line-through')}>
                            <BulletDiff source={bullet.source} rewritten={bullet.rewritten} />
                            <GroundednessBadge flags={bulletFlags(groundedness, entry.entryId, bullet.sourceIndex)} />
                          </span>
                        </label>
                        {bullet.included && (
                          <Textarea
                            className="mt-2"
                            rows={2}
                            value={bullet.rewritten}
                            onChange={(e) => updateBullet(entry.entryId, bullet.sourceIndex, e.target.value)}
                          />
                        )}
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            )
          })}

          {otherEntries.length > 0 && (
            <div className="mb-4 rounded-xl border border-border bg-card p-5">
              <h3>Other Entries</h3>
              <p className="text-sm text-muted-foreground">
                Selection left these out. Adding one includes its bullets exactly as written in your Master Data.
              </p>
              {includedBullets > MAX_BULLETS_ONE_PAGE && (
                <p role="status" className="mt-2 text-sm">
                  The CV may no longer fit on one page; the page check after rendering is the final word.
                </p>
              )}
              <ul className="mt-3 flex flex-col gap-2" aria-label="Other Entries">
                {otherEntries.map((other) => (
                  <li key={other.id} className="flex items-center gap-3">
                    <span className="flex-1">{entryLabel(other, other.id)}</span>
                    <Button type="button" variant="outline" size="sm" onClick={() => addEntry(other)}>
                      Add {entryLabel(other, other.id)}
                    </Button>
                  </li>
                ))}
              </ul>
            </div>
          )}

          {coverLetter !== null && (
            <div className="mb-4 rounded-xl border border-border bg-card p-5">
              <h3>
                Cover Letter
                <GroundednessBadge flags={groundedness?.coverLetter ?? []} />
              </h3>
              <Textarea rows={12} value={coverLetter} onChange={(e) => setCoverLetter(e.target.value)} />
              <ul className="mt-4 space-y-2" aria-label="Cover Letter paragraphs">
                {coverLetter
                  .split(/\n\s*\n/)
                  .map((p) => p.trim())
                  .filter(Boolean)
                  .map((paragraph, i) => (
                    <li key={i} className="flex items-start gap-3 text-sm">
                      <span className="flex-1 text-muted-foreground">{paragraph}</span>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => {
                          setSavedSnippetId(null)
                          setSnippetDraft(paragraph)
                        }}
                      >
                        Save as snippet
                      </Button>
                    </li>
                  ))}
              </ul>
              {savedSnippetId && (
                <p role="status" className="mt-3 text-sm">
                  Saved as Cover Letter Snippet <Link to={`/snippets/${savedSnippetId}`}>{savedSnippetId}</Link>.
                </p>
              )}
              {snippetDraft !== null && (
                <div className="mt-4 rounded-lg border border-border p-4">
                  <h4>Save as Cover Letter Snippet</h4>
                  <SnippetForm
                    key={snippetDraft}
                    initialBody={snippetDraft}
                    onCancel={() => setSnippetDraft(null)}
                    onCreated={(created) => {
                      setSnippetDraft(null)
                      setSavedSnippetId(created.id)
                    }}
                  />
                </div>
              )}
            </div>
          )}

          <Field>
            <FieldLabel htmlFor="generation-slug">Name this Generation</FieldLabel>
            <Input
              id="generation-slug"
              value={slug}
              onChange={(e) => setSlug(e.target.value)}
              placeholder="acme-corp"
              aria-describedby="generation-slug-hint"
            />
            <FieldDescription id="generation-slug-hint">
              Lowercase kebab-case, e.g. "acme-corp". Reusing a name is fine: each render is saved to its own
              folder, named with this prefix plus a UTC timestamp, so earlier renders are never overwritten.
            </FieldDescription>
          </Field>

          {renderError && (
            <p role="alert" className="font-medium text-destructive">
              {renderError}
            </p>
          )}

          <div className="mt-6 flex gap-3">
            <Tooltip>
              <TooltipTrigger asChild>
                <Button onClick={handleRender} disabled={rendering}>
                  {rendering ? 'Rendering…' : render ? 'Re-render' : 'Approve Text Review'}
                </Button>
              </TooltipTrigger>
              <TooltipContent>Renders the Tailored CV PDF from your edits above</TooltipContent>
            </Tooltip>
          </div>
        </section>
      )}

      {render && (
        <section>
          <h2>Visual Review</h2>
          {jobListingId && !linkError && (
            <p>
              Linked to <strong>{jobListing ? jobListingHeading(jobListing) : jobListingId}</strong>'s Application.
            </p>
          )}
          {linkError && (
            <p role="alert" className="font-medium text-destructive">
              Rendered, but failed to link this Generation to the Application: {linkError}
            </p>
          )}
          {render.cvPageCount !== 1 && (
            <p role="alert" className="font-medium text-destructive">
              The CV rendered to {render.cvPageCount} pages — it should be one. Trim a bullet or Entry above and
              re-render.
            </p>
          )}
          {render.coverLetterPageCount !== undefined && render.coverLetterPageCount > 1 && (
            <p role="alert" className="font-medium text-destructive">
              The Cover Letter rendered to {render.coverLetterPageCount} pages — it should be one. Shorten the
              letter above and re-render.
            </p>
          )}
          <div className="mb-2 flex flex-wrap items-center gap-2">
            <ParsabilityBadge result={render.atsReports.cv} label="CV" />
            {render.atsReports.coverLetter && (
              <ParsabilityBadge result={render.atsReports.coverLetter} label="Cover Letter" />
            )}
            <Link to={atsReportPath(render.slug)} target="_blank" className="text-sm">
              Open the ATS Report ↗
            </Link>
          </div>
          <iframe
            className="block h-[min(800px,75vh)] w-full rounded-xl border border-border"
            title="Tailored CV preview"
            src={generationFileUrl(render.slug, 'cv.pdf')}
          />
          <p>
            <a href={generationFileUrl(render.slug, 'cv.pdf')} download={`${render.slug}-cv.pdf`}>
              Download CV (PDF)
            </a>
            {render.coverLetterPath && (
              <>
                {' · '}
                <a href={generationFileUrl(render.slug, 'cover-letter.pdf')} download={`${render.slug}-cover-letter.pdf`}>
                  Download Cover Letter (PDF)
                </a>
                {' · '}
                <a href={generationFileUrl(render.slug, 'cover-letter.txt')} download={`${render.slug}-cover-letter.txt`}>
                  Download Cover Letter (Text)
                </a>
              </>
            )}
          </p>
        </section>
      )}
    </>
  )
}
