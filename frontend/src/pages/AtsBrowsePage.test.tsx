import { describe, expect, it } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import AtsBrowsePage from '@/pages/AtsBrowsePage'
import { renderPage } from '@/test/render'
import { requestsTo, server } from '@/test/server'

function role(board: string) {
  return {
    title: `${board} engineer`,
    location: 'Remote',
    url: `https://example.com/${board}/1`,
    description: 'Build things.',
    alreadySaved: false,
    new: false,
  }
}

function trackedBoard(slug: string) {
  return { id: slug, provider: 'greenhouse', slug, newCount: 0 }
}

// held is an answer the test releases by hand, to order two fetches.
function held() {
  let release = () => {}
  const wait = new Promise<void>((resolve) => {
    release = resolve
  })
  return { wait, release }
}

describe('AtsBrowsePage', () => {
  it('AtsBrowsePage_FormEditedAfterFetch_SavesUnderTheListedBoard', async () => {
    server.use(
      http.get('/api/ats/tracked-boards', () => HttpResponse.json([])),
      http.get('/api/ats/greenhouse/acme/listings', () => HttpResponse.json([role('acme')])),
      http.post('/api/job-listings', () => HttpResponse.json({ id: 'saved' })),
    )
    const { user } = renderPage(<AtsBrowsePage />)

    const slug = screen.getByLabelText('Board slug')
    await user.type(slug, 'acme')
    await user.click(screen.getByRole('button', { name: 'Fetch open roles' }))
    await screen.findByText('acme engineer')

    await user.clear(slug)
    await user.type(slug, 'globex')
    await user.click(screen.getByLabelText('Provider'))
    await user.click(screen.getByRole('option', { name: 'Lever' }))
    await user.click(screen.getByRole('button', { name: 'Save as Job Listing' }))

    await screen.findByText(/Already saved/)
    const [saved] = await requestsTo('/api/job-listings')
    expect(saved.body).toMatchObject({ company: 'Acme' })
  })

  it.each([
    ['roles', () => HttpResponse.json([role('acme')])],
    ['an error', () => new HttpResponse('board unavailable', { status: 502 })],
  ])('AtsBrowsePage_StaleFetchAnswersWith_%s_IsIgnored', async (_, staleAnswer) => {
    const acme = held()
    const globex = held()
    let acmeAnswered = false
    server.use(
      http.get('/api/ats/tracked-boards', () => HttpResponse.json([trackedBoard('acme'), trackedBoard('globex')])),
      http.get('/api/ats/greenhouse/acme/listings', async () => {
        await acme.wait
        acmeAnswered = true
        return staleAnswer()
      }),
      http.get('/api/ats/greenhouse/globex/listings', async () => {
        await globex.wait
        return HttpResponse.json([role('globex')])
      }),
    )
    const { user } = renderPage(<AtsBrowsePage />)
    // Lets the released answer travel back through fetch to the page.
    const settle = () => new Promise((resolve) => setTimeout(resolve, 50))

    await user.click(await screen.findByRole('button', { name: /^acme/ }))
    await user.click(screen.getByRole('button', { name: /^globex/ }))

    // The older fetch answers first: the latest one is still loading.
    acme.release()
    await waitFor(() => expect(acmeAnswered).toBe(true))
    await settle()
    expect(screen.getByRole('button', { name: 'Fetching…' })).toBeDisabled()
    expect(screen.queryByText('acme engineer')).not.toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()

    globex.release()
    expect(await screen.findByText('globex engineer')).toBeInTheDocument()
  })

  it('AtsBrowsePage_OlderFetchAnswersLast_KeepsTheLatestBoard', async () => {
    const acme = held()
    let acmeAnswered = false
    server.use(
      http.get('/api/ats/tracked-boards', () => HttpResponse.json([trackedBoard('acme'), trackedBoard('globex')])),
      http.get('/api/ats/greenhouse/acme/listings', async () => {
        await acme.wait
        acmeAnswered = true
        return HttpResponse.json([role('acme')])
      }),
      http.get('/api/ats/greenhouse/globex/listings', () => HttpResponse.json([role('globex')])),
    )
    const { user } = renderPage(<AtsBrowsePage />)

    await user.click(await screen.findByRole('button', { name: /^acme/ }))
    await user.click(screen.getByRole('button', { name: /^globex/ }))
    await screen.findByText('globex engineer')

    acme.release()
    await waitFor(() => expect(acmeAnswered).toBe(true))
    await new Promise((resolve) => setTimeout(resolve, 50))
    expect(screen.getByText('globex engineer')).toBeInTheDocument()
    expect(screen.queryByText('acme engineer')).not.toBeInTheDocument()
  })

  it('AtsBrowsePage_BoardThatFailed_IsMarkedWithTheReason', async () => {
    server.use(
      http.get('/api/ats/tracked-boards', () =>
        HttpResponse.json([{ ...trackedBoard('acme'), error: 'board not found' }, { ...trackedBoard('globex'), newCount: 2 }]),
      ),
    )
    const { user } = renderPage(<AtsBrowsePage />)

    const failed = await screen.findByRole('button', { name: /acme.*could not check/ })
    expect(screen.getByRole('button', { name: /globex.*2 new/ })).not.toHaveTextContent('could not check')

    await user.hover(failed)
    expect(await screen.findAllByText('Could not check: board not found')).not.toHaveLength(0)
  })
})
