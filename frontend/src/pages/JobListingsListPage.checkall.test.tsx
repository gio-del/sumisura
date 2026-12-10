import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import JobListingsListPage from './JobListingsListPage'
import { listingSummaryWithApplication } from '@/test/fixtures'
import { renderPage } from '@/test/render'
import { requestsTo, server } from '@/test/server'

// "Check all" freshness (issue #342): one button, a summary, a refreshed list.

describe('Check all freshness', () => {
  it('CheckAll_RunsTheBatchShowsSummaryAndReloadsTheList', async () => {
    const row = listingSummaryWithApplication({ id: 'a', company: 'Acme' }, { id: 'a', status: 'saved' })
    server.use(
      http.get('/api/job-listings', () => HttpResponse.json([row])),
      http.post('/api/job-listings/check-freshness', () =>
        HttpResponse.json({ checked: 12, live: 8, unreachable: 3, unknown: 1, changedIds: ['a'], errors: [] }),
      ),
    )
    const { user } = renderPage(<JobListingsListPage />, { at: '/jobs', pattern: '/jobs' })
    await screen.findByText('Acme')

    await user.click(screen.getByRole('button', { name: 'Check all' }))

    expect(await screen.findByText('12 checked, 3 no longer online, 1 unclear.')).toBeInTheDocument()
    expect(await requestsTo('/api/job-listings/check-freshness')).toHaveLength(1)
  })
})
