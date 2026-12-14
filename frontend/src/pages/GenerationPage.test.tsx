import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import type { UserEvent } from '@testing-library/user-event'
import { http, HttpResponse } from 'msw'
import GenerationPage from './GenerationPage'
import type { Application, GenerateResult, IndexedGeneration, RenderResult, SelectedEntry } from '@/api/types'
import {
  application,
  entry,
  generateResult,
  generationEntries,
  listingWithApplication,
  renderResult,
} from '@/test/fixtures'
import { renderPage } from '@/test/render'
import { recordedRequests, requestsTo, server } from '@/test/server'

const RENDER_PATH = '/api/generations/render'
const RECORD_PATH = '/api/applications/acme/generations'

interface Backend {
  generate?: GenerateResult
  render?: RenderResult | { error: string }
  record?: Application | { error: string }
  generations?: IndexedGeneration[]
}

/**
 * standUp declares the endpoints the page touches. Every response is faked at
 * the HTTP boundary and nothing below it, so the real @/api/client assembles
 * the paths and bodies asserted on below.
 */
function standUp(backend: Backend = {}) {
  server.use(
    http.get('/api/master-data/entries', () => HttpResponse.json(generationEntries())),
    // The detail endpoint answers with the {jobListing, application} pair
    // (issue #94); the Generation page reads its Job Listing out of it.
    http.get('/api/job-listings/acme', () =>
      HttpResponse.json(listingWithApplication({ company: 'Acme' })),
    ),
    http.get('/api/generations', () => HttpResponse.json(backend.generations ?? [])),
    http.post('/api/generations', () => HttpResponse.json(backend.generate ?? generateResult())),
    http.post(RENDER_PATH, () => {
      const result = backend.render ?? renderResult()
      return 'error' in result ? new HttpResponse(result.error, { status: 500 }) : HttpResponse.json(result)
    }),
    http.post(RECORD_PATH, () => {
      const result = backend.record ?? application()
      return 'error' in result ? new HttpResponse(result.error, { status: 500 }) : HttpResponse.json(result)
    }),
  )
}

/** openTextReview runs a Generation and waits for the Text Review checkpoint. */
async function openTextReview(options: { tracked?: boolean } = {}) {
  const tracked = options.tracked ?? true
  const page = tracked
    ? renderPage(<GenerationPage />, { at: '/jobs/acme/generate', pattern: '/jobs/:id/generate' })
    : renderPage(<GenerationPage />, { at: '/generate', pattern: '/generate' })
  await page.user.click(await screen.findByRole('button', { name: 'Start Generation' }))
  await screen.findByRole('heading', { name: /Text Review/ })
  return page
}

async function approveTextReview(user: UserEvent) {
  await user.click(screen.getByRole('button', { name: 'Approve Text Review' }))
}

/** renderedSelection is the Selection the app actually sent to Render. */
async function renderedSelection(): Promise<SelectedEntry[]> {
  const [request] = await requestsTo(RENDER_PATH)
  return (request.body as { selection: { entries: SelectedEntry[] } }).selection.entries
}

async function recordedBody(): Promise<Record<string, unknown>> {
  const [request] = await requestsTo(RECORD_PATH)
  return request.body as Record<string, unknown>
}

describe('Text Review decisions reaching Render', () => {
  it('Render_InvalidGenerationName_RejectsItLocallyWithoutSendingAnything', async () => {
    standUp()
    const { user } = await openTextReview()

    await user.clear(screen.getByLabelText('Name this Generation'))
    await user.type(screen.getByLabelText('Name this Generation'), 'Acme Corp')
    await approveTextReview(user)

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Name must be lowercase kebab-case, e.g. "acme-corp".',
    )
    expect(await requestsTo(RENDER_PATH)).toHaveLength(0)
  })

  it('Render_EntryExcludedAtTextReview_LeavesThatEntryOutOfWhatIsRendered', async () => {
    standUp()
    const { user } = await openTextReview()

    await user.click(screen.getByRole('checkbox', { name: 'Pathfinder' }))
    await approveTextReview(user)

    await screen.findByRole('heading', { name: 'Visual Review' })
    expect((await renderedSelection()).map((e) => e.entryId)).toEqual(['globex-backend'])
  })

  it('Render_BulletExcludedAtTextReview_LeavesThatBulletOutOfWhatIsRendered', async () => {
    standUp()
    const { user } = await openTextReview()

    await user.click(screen.getByRole('checkbox', { name: 'Owned deploys end to end.' }))
    await approveTextReview(user)

    await screen.findByRole('heading', { name: 'Visual Review' })
    const selection = await renderedSelection()
    expect(selection[0].bullets.map((b) => b.rewritten)).toEqual(['Built a Go HTTP API.'])
    expect(selection[1].bullets).toHaveLength(2)
  })

  it('Render_EveryBulletOfAnEntryExcluded_DropsThatEntryEntirely', async () => {
    standUp()
    const { user } = await openTextReview()

    await user.click(screen.getByRole('checkbox', { name: 'Wrote a route planner.' }))
    await user.click(screen.getByRole('checkbox', { name: 'Published it as open source.' }))
    await approveTextReview(user)

    await screen.findByRole('heading', { name: 'Visual Review' })
    expect((await renderedSelection()).map((e) => e.entryId)).toEqual(['globex-backend'])
  })

  it('Render_EditedBullet_SendsTheCorrectedTextRatherThanTheRewrite', async () => {
    standUp()
    const { user } = await openTextReview()

    const editor = screen.getAllByRole('textbox').find((t) => (t as HTMLTextAreaElement).value === 'Built a Go HTTP API.')!
    await user.clear(editor)
    await user.type(editor, 'Built a Go HTTP API serving 2k rps.')
    await approveTextReview(user)

    await screen.findByRole('heading', { name: 'Visual Review' })
    const selection = await renderedSelection()
    expect(selection[0].bullets[0].rewritten).toBe('Built a Go HTTP API serving 2k rps.')
  })
})

describe('Recording the Generation against an Application', () => {
  // The Generate -> Text Review -> Render -> record order is the pipeline
  // CONTEXT.md describes; asserting it as a sequence is what stops a refactor
  // quietly reordering or dropping a step.
  it('Generation_TrackedApplication_RunsGenerateThenRenderThenRecordInThatOrder', async () => {
    standUp()
    const { user } = await openTextReview()

    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    const posts = (await recordedRequests()).filter((r) => r.method === 'POST').map((r) => r.path)
    expect(posts).toEqual(['/api/generations', RENDER_PATH, RECORD_PATH])
  })

  it('Generation_DefaultMode_RecordsNothingAgainstAnyApplication', async () => {
    standUp()
    const { user } = await openTextReview({ tracked: false })

    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    const posts = (await recordedRequests()).filter((r) => r.method === 'POST').map((r) => r.path)
    expect(posts).toEqual(['/api/generations', RENDER_PATH])
  })

  it('RecordedGeneration_SuccessfulRender_CarriesTheEntryIdsSelectionChose', async () => {
    standUp()
    const { user } = await openTextReview()

    await user.click(screen.getByRole('checkbox', { name: 'Pathfinder' }))
    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    expect(await recordedBody()).toMatchObject({
      slug: 'acme',
      cvPath: 'output/acme/cv.pdf',
      entryIds: ['globex-backend'],
    })
  })

  it('RecordedGeneration_SuccessfulRender_CarriesUsageLanguageAndGroundedness', async () => {
    standUp({
      generate: generateResult({
        language: 'it',
        groundedness: { bullets: [{ entryId: 'globex-backend', sourceIndex: 0, flags: [] }] },
      }),
    })
    const { user } = await openTextReview()

    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    expect(await recordedBody()).toMatchObject({
      language: 'it',
      usage: { inputTokens: 1200, outputTokens: 340, estimatedCostUsd: 0.0421 },
      groundedness: { bullets: [{ entryId: 'globex-backend', sourceIndex: 0, flags: [] }] },
    })
  })

  // Issue #198: the ATS Report Render returned is kept on the record, and
  // Visual Review links to its full view.
  it('RecordedGeneration_SuccessfulRender_CarriesTheATSReports', async () => {
    const atsReports = { cv: { status: 'warning' as const, missingFields: ['Phone'], extractedText: 'Jane Doe' } }
    standUp({ render: renderResult({ atsReports }) })
    const { user } = await openTextReview()

    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    expect(await recordedBody()).toMatchObject({ atsReports })
    expect(screen.getByRole('link', { name: 'Open the ATS Report ↗' })).toHaveAttribute('href', '/generations/acme/ats')
  })

  // sourceSnippetIds records which Cover Letter Snippets were used. A run
  // that produced no Cover Letter must not contribute to that tracking —
  // absent has to keep meaning "no Snippet used", not "we did not check".
  it('RecordedGeneration_CoverLetterProduced_CarriesItsSourceSnippetIds', async () => {
    standUp({
      generate: generateResult({
        coverLetter: { body: 'Dear Acme,', sourceSnippetIds: ['opening-warm', 'closing-standard'] },
      }),
      render: renderResult({ coverLetterPath: 'output/acme/cover-letter.pdf' }),
    })
    const { user } = await openTextReview()

    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    expect(await recordedBody()).toMatchObject({
      coverLetterPath: 'output/acme/cover-letter.pdf',
      sourceSnippetIds: ['opening-warm', 'closing-standard'],
    })
  })

  it('RecordedGeneration_NoCoverLetterRendered_OmitsSourceSnippetIdsEntirely', async () => {
    standUp({
      generate: generateResult({
        coverLetter: { body: 'Dear Acme,', sourceSnippetIds: ['opening-warm'] },
      }),
      render: renderResult(),
    })
    const { user } = await openTextReview()

    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    expect(await recordedBody()).not.toHaveProperty('sourceSnippetIds')
  })

  it('VisualReview_CoverLetterOverOnePage_WarnsWithThePageCount', async () => {
    standUp({
      generate: generateResult({ coverLetter: { body: 'Dear Acme,', sourceSnippetIds: [] } }),
      render: renderResult({ coverLetterPath: 'output/acme/cover-letter.pdf', coverLetterPageCount: 2 }),
    })
    const { user } = await openTextReview()

    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    expect(screen.getByRole('alert')).toHaveTextContent('The Cover Letter rendered to 2 pages')
  })

  it('VisualReview_CoverLetterOnePage_ShowsNoPageWarning', async () => {
    standUp({
      generate: generateResult({ coverLetter: { body: 'Dear Acme,', sourceSnippetIds: [] } }),
      render: renderResult({ coverLetterPath: 'output/acme/cover-letter.pdf', coverLetterPageCount: 1 }),
    })
    const { user } = await openTextReview()

    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    expect(screen.queryByText(/Cover Letter rendered to/)).not.toBeInTheDocument()
  })

  it('Generation_RenderFails_SurfacesTheErrorAndRecordsNothing', async () => {
    standUp({ render: { error: 'typst exited with status 1' } })
    const { user } = await openTextReview()

    await approveTextReview(user)

    expect(await screen.findByRole('alert')).toHaveTextContent('typst exited with status 1')
    expect(screen.queryByRole('heading', { name: 'Visual Review' })).not.toBeInTheDocument()
    expect(await requestsTo(RECORD_PATH)).toHaveLength(0)
  })

  // A bookkeeping failure must never cost the user the PDF they waited for.
  it('Generation_RecordFails_KeepsTheRenderedPdfOnScreenAndSaysRecordingFailed', async () => {
    standUp({ record: { error: 'application not found' } })
    const { user } = await openTextReview()

    await approveTextReview(user)

    expect(await screen.findByRole('heading', { name: 'Visual Review' })).toBeInTheDocument()
    expect(screen.getByTitle('Tailored CV preview')).toHaveAttribute(
      'src',
      '/api/generations/acme/cv.pdf',
    )
    expect(screen.getByRole('link', { name: 'Download CV (PDF)' })).toBeInTheDocument()
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Rendered, but failed to link this Generation to the Application: application not found',
    )
  })
})

describe('About me and tag rows (issue #232)', () => {
  function withAboutMe() {
    const base = generateResult()
    return generateResult({
      selection: {
        summary: 'Backend engineer who ships Go APIs.',
        entries: base.selection.entries.map((e, i) => (i === 0 ? { ...e, tags: ['Go', 'HTTP'] } : e)),
      },
      groundedness: { summary: [{ sentence: 'Backend engineer who ships Go APIs.', reason: 'no-source-match' }] },
    })
  }

  it('TextReview_ShowsTheAboutMeWithItsFlagsAndTheTagRows', async () => {
    standUp({ generate: withAboutMe() })
    await openTextReview()

    expect(screen.getByRole('heading', { name: /About me/ })).toHaveTextContent('1 flagged')
    expect(screen.getByLabelText('About me')).toHaveValue('Backend engineer who ships Go APIs.')
    expect(screen.getByLabelText('Tags')).toHaveTextContent('GoHTTP')
  })

  it('Render_SendsTheEditedAboutMeAndTheTagRows', async () => {
    standUp({ generate: withAboutMe() })
    const { user } = await openTextReview()

    const aboutMe = screen.getByLabelText('About me')
    await user.clear(aboutMe)
    await user.type(aboutMe, 'Edited by me.')
    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    const [request] = await requestsTo(RENDER_PATH)
    const selection = (request.body as { selection: { summary?: string; entries: SelectedEntry[] } }).selection
    expect(selection.summary).toBe('Edited by me.')
    expect(selection.entries[0].tags).toEqual(['Go', 'HTTP'])
  })

  it('Render_WithoutAnAboutMe_SendsNone', async () => {
    standUp()
    const { user } = await openTextReview()

    expect(screen.queryByLabelText('About me')).toBeNull()
    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    const [request] = await requestsTo(RENDER_PATH)
    expect((request.body as { selection: { summary?: string } }).selection.summary).toBeUndefined()
  })
})

describe('Headline and employer role choice (issue #238)', () => {
  const profile = {
    name: 'Jane Doe',
    location: 'Milan',
    email: 'jane@example.com',
    phone: '',
    linkedin: '',
    github: '',
    headline: 'AI Engineer',
    headlineOptions: ['AI Engineer', 'Data Engineer'],
    employers: [{ employer: 'Acme', role: 'AI & Data Engineer', roleOptions: ['Data Engineer'] }],
    education: [],
    publications: [],
    certifications: [],
    awards: [],
    activities: [],
    languages: [],
  }

  function withTitles() {
    const base = generateResult()
    return generateResult({
      selection: { ...base.selection, headline: 'Data Engineer', employerRoles: [{ employer: 'Acme', role: 'AI & Data Engineer' }] },
    })
  }

  it('Render_SendsTheChosenTitlesAndTheOnesTheUserSwitchedTo', async () => {
    standUp({ generate: withTitles() })
    server.use(http.get('/api/master-data/profile', () => HttpResponse.json(profile)))
    const { user } = await openTextReview()

    expect(await screen.findByRole('combobox', { name: 'Headline' })).toHaveTextContent('Data Engineer')
    await user.click(await screen.findByRole('combobox', { name: 'Role at Acme' }))
    await user.click(await screen.findByRole('option', { name: 'Data Engineer' }))
    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    const [request] = await requestsTo(RENDER_PATH)
    const selection = (request.body as { selection: { headline?: string; employerRoles?: { employer: string; role: string }[] } }).selection
    expect(selection.headline).toBe('Data Engineer')
    expect(selection.employerRoles).toEqual([{ employer: 'Acme', role: 'Data Engineer' }])
  })

  it('Render_WithoutTitles_SendsNone', async () => {
    standUp()
    const { user } = await openTextReview()

    expect(screen.queryByRole('heading', { name: 'Titles' })).toBeNull()
    await approveTextReview(user)
    await screen.findByRole('heading', { name: 'Visual Review' })

    const [request] = await requestsTo(RENDER_PATH)
    const selection = (request.body as { selection: { headline?: string; employerRoles?: unknown } }).selection
    expect(selection.headline).toBeUndefined()
    expect(selection.employerRoles).toBeUndefined()
  })
})

describe('Text clean-up (issue #231)', () => {
  it('TextReview_ShowsScoresBeforeAndAfterForEachCleanedText', async () => {
    standUp({
      generate: generateResult({
        cleanup: {
          available: true,
          texts: [
            { kind: 'bullets', scoreBefore: 0.42, scoreAfter: 0.4, tier: 'moderate', charsChanged: 3 },
            { kind: 'coverLetter', scoreBefore: null, scoreAfter: null, tier: 'uncalibrated', charsChanged: 1 },
          ],
        },
      }),
    })
    await openTextReview()

    const block = screen.getByLabelText('Text clean-up')
    expect(block).toHaveTextContent('Bullets: score 0.42 before, 0.40 after, tier moderate, 3 characters changed')
    expect(block).toHaveTextContent('Cover letter: score n/a before, n/a after, tier uncalibrated, 1 character changed')
  })

  it('TextReview_WhenCleanupIsUnavailable_SaysSoAndStillAllowsApproval', async () => {
    standUp({ generate: generateResult({ cleanup: { available: false, reason: 'python3 is not installed', texts: [] } }) })
    const { user } = await openTextReview()

    expect(screen.getByText(/Text clean-up not available: python3 is not installed/)).toBeInTheDocument()
    await approveTextReview(user)
    expect(await screen.findByRole('heading', { name: 'Visual Review' })).toBeInTheDocument()
  })
})

describe('Saving a Cover Letter paragraph as a Snippet (issue #284)', () => {
  const SNIPPETS_PATH = '/api/master-data/cover-letter-snippets'
  const letter = () =>
    generateResult({ coverLetter: { body: 'First paragraph.\n\nSecond paragraph.', sourceSnippetIds: [] } })

  it('SaveAsSnippet_OpensTheFormPrefilledWithThatParagraph', async () => {
    standUp({ generate: letter() })
    const { user } = await openTextReview()

    const buttons = screen.getAllByRole('button', { name: 'Save as snippet' })
    expect(buttons).toHaveLength(2)
    await user.click(buttons[1])

    expect(screen.getByLabelText('Body')).toHaveValue('Second paragraph.')
    expect(await requestsTo(SNIPPETS_PATH)).toHaveLength(0)
  })

  it('SaveAsSnippet_Submit_PostsKindTagsAndBody', async () => {
    standUp({ generate: letter() })
    server.use(
      http.post(SNIPPETS_PATH, () =>
        HttpResponse.json({ id: 'closing', kind: 'closing', tags: ['warm'], body: 'First paragraph.', version: 'v1' }, { status: 201 }),
      ),
    )
    const { user } = await openTextReview()
    await user.click(screen.getAllByRole('button', { name: 'Save as snippet' })[0])
    await user.type(screen.getByLabelText(/^Kind/), 'closing')
    await user.type(screen.getByLabelText(/^Tags/), 'warm, short')
    await user.click(screen.getByRole('button', { name: 'Create' }))

    expect(await screen.findByRole('status')).toHaveTextContent('Saved as Cover Letter Snippet closing')
    const [request] = await requestsTo(SNIPPETS_PATH)
    expect(request.body).toEqual({ kind: 'closing', tags: ['warm', 'short'], body: 'First paragraph.' })
  })

  it('SaveAsSnippet_WhenBackendRefuses_ShowsTheErrorAndKeepsTheForm', async () => {
    standUp({ generate: letter() })
    server.use(http.post(SNIPPETS_PATH, () => new HttpResponse('snippet already exists', { status: 409 })))
    const { user } = await openTextReview()
    await user.click(screen.getAllByRole('button', { name: 'Save as snippet' })[0])
    await user.type(screen.getByLabelText(/^Kind/), 'closing')
    await user.click(screen.getByRole('button', { name: 'Create' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('snippet already exists')
    expect(screen.getByLabelText('Body')).toBeInTheDocument()
  })

  it('SaveAsSnippet_Cancel_WritesNothing', async () => {
    standUp({ generate: letter() })
    const { user } = await openTextReview()
    await user.click(screen.getAllByRole('button', { name: 'Save as snippet' })[0])
    await user.click(screen.getByRole('button', { name: 'Cancel' }))

    expect(screen.queryByLabelText('Body')).not.toBeInTheDocument()
    expect(await requestsTo(SNIPPETS_PATH)).toHaveLength(0)
  })
})

describe('Job Description terms missing from the CV (issue #325)', () => {
  it('TextReview_MissingTerms_AreListedWithTheUnselectedEntryThatHasThem', async () => {
    standUp({
      generate: generateResult({
        jobTerms: { missing: [{ term: 'rust', count: 3, entryIds: ['globex-backend'] }, { term: 'terraform', count: 2 }] },
      }),
    })
    await openTextReview()

    const list = screen.getByRole('list', { name: 'Job Description terms not in the CV' })
    expect(list).toHaveTextContent('rust (3×) — in')
    expect(list).toHaveTextContent('not selected')
    expect(list).toHaveTextContent('terraform (2×)')
  })

  it('TextReview_NoMissingTerms_ShowsNoPanel', async () => {
    standUp({ generate: generateResult({ jobTerms: {} }) })
    await openTextReview()

    expect(screen.queryByRole('list', { name: 'Job Description terms not in the CV' })).not.toBeInTheDocument()
  })
})

describe('starting from a previous Generation', () => {
  const approved: IndexedGeneration = {
    slug: 'acme-20260101-100000',
    createdAt: '2026-01-01T10:00:00Z',
    recorded: true,
    applicationId: 'acme',
    company: 'Acme',
    jobTitle: 'Go Engineer',
    hasCv: true,
    hasCoverLetter: false,
    hasAtsReport: false,
  }
  const unrecorded: IndexedGeneration = { ...approved, slug: 'default-20260102-100000', recorded: false }

  it('lists only approved Generations and sends the chosen one as basedOn', async () => {
    standUp({ generations: [approved, unrecorded] })
    const { user } = renderPage(<GenerationPage />, { at: '/generate', pattern: '/generate' })

    const menu = await screen.findByLabelText('Parti da una Generation precedente')
    expect(screen.getAllByRole('option').map((o) => o.textContent)).toEqual([
      'Nessuna (da zero)',
      'Acme — Go Engineer (2026-01-01)',
    ])
    await user.selectOptions(menu, approved.slug)
    await user.click(screen.getByRole('button', { name: 'Start Generation' }))
    await screen.findByRole('heading', { name: /Text Review/ })

    const [request] = (await requestsTo('/api/generations')).filter((r) => r.method === 'POST')
    expect((request.body as { basedOn?: string }).basedOn).toBe(approved.slug)
  })

  it('sends no basedOn by default and hides the menu with nothing approved', async () => {
    standUp()
    const { user } = renderPage(<GenerationPage />, { at: '/generate', pattern: '/generate' })
    await user.click(await screen.findByRole('button', { name: 'Start Generation' }))
    await screen.findByRole('heading', { name: /Text Review/ })
    expect(screen.queryByLabelText('Parti da una Generation precedente')).toBeNull()
    const posts = (await requestsTo('/api/generations')).filter((r) => r.method === 'POST')
    expect((posts[0].body as { basedOn?: string }).basedOn).toBeUndefined()
  })
})

describe('Adding an Entry Selection left out (issue #319)', () => {
  const extra = entry({
    id: 'side-project',
    type: 'project',
    name: 'Side Project',
    employer: undefined,
    role: undefined,
    tags: ['go', 'rust'],
    bullets: ['Shipped a side project.'],
  })

  function standUpWithExtra() {
    standUp()
    server.use(
      http.get('/api/master-data/entries', () => HttpResponse.json([...generationEntries(), extra])),
    )
  }

  it('TextReview_ListsEntriesSelectionLeftOut_NotTheChosenOnes', async () => {
    standUpWithExtra()
    await openTextReview()

    const list = screen.getByRole('list', { name: 'Other Entries' })
    expect(list).toHaveTextContent('Side Project')
    expect(list).not.toHaveTextContent('Pathfinder')
  })

  it('Render_AddedEntry_SendsItsOriginalBulletsAndFirstTagsWithoutCallingClaudeAgain', async () => {
    standUpWithExtra()
    const { user } = await openTextReview()

    await user.click(screen.getByRole('button', { name: 'Add Side Project' }))
    await approveTextReview(user)

    await screen.findByRole('heading', { name: 'Visual Review' })
    const added = (await renderedSelection()).find((e) => e.entryId === 'side-project')
    expect(added?.bullets).toEqual([
      { sourceIndex: 0, source: 'Shipped a side project.', rewritten: 'Shipped a side project.' },
    ])
    expect(added?.tags).toEqual(['go', 'rust'])
    expect((await requestsTo('/api/generations')).filter((r) => r.method === 'POST')).toHaveLength(1)
  })

  it('TextReview_AddedEntryRemoved_GoesBackToTheListAndIsNotRendered', async () => {
    standUpWithExtra()
    const { user } = await openTextReview()

    await user.click(screen.getByRole('button', { name: 'Add Side Project' }))
    await user.click(screen.getByRole('button', { name: 'Remove Side Project' }))
    expect(screen.getByRole('button', { name: 'Add Side Project' })).toBeInTheDocument()
    await approveTextReview(user)

    await screen.findByRole('heading', { name: 'Visual Review' })
    expect((await renderedSelection()).map((e) => e.entryId)).not.toContain('side-project')
  })
})
