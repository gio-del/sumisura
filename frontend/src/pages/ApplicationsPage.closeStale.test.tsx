import { describe, expect, it } from 'vitest'
import { screen, within } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import ApplicationsPage from './ApplicationsPage'
import { applicationGroups, listingSummaryWithApplication } from '@/test/fixtures'
import { renderPage } from '@/test/render'
import { requestsTo, server } from '@/test/server'

const CLOSE_PATH = '/api/applications/close-stale'

function staleSent(id: string, company: string, version: string) {
  return listingSummaryWithApplication({ id, company }, { status: 'sent', isStale: true, version })
}

function show(groups = applicationGroups({
  sent: [
    staleSent('acme', 'Acme', 'v-acme'),
    staleSent('globex', 'Globex', 'v-globex'),
    listingSummaryWithApplication({ id: 'initech', company: 'Initech' }, { status: 'sent', isStale: false }),
  ],
})) {
  server.use(http.get('/api/applications', () => HttpResponse.json(groups)))
  return renderPage(<ApplicationsPage />, { at: '/applications', pattern: '/applications' })
}

describe('ApplicationsPage close stale', () => {
  it('CloseStale_Preview_ListsOnlyStaleSentAllTickedAndConfirmsTheTickedOnes', async () => {
    server.use(
      http.post(CLOSE_PATH, () =>
        HttpResponse.json({ closed: 1, results: [{ id: 'acme', outcome: 'closed' }] }),
      ),
    )
    const { user } = show()

    await user.click(await screen.findByRole('button', { name: 'Close stale Applications (2)' }))
    const dialog = await screen.findByRole('alertdialog')
    const boxes = within(dialog).getAllByRole('checkbox')
    expect(boxes).toHaveLength(2)
    boxes.forEach((b) => expect(b).toBeChecked())
    expect(within(dialog).queryByText('Initech')).not.toBeInTheDocument()

    await user.click(within(dialog).getByRole('checkbox', { name: /Globex/ }))
    await user.click(within(dialog).getByRole('button', { name: 'Close 1 as no response' }))

    const sent = await requestsTo(CLOSE_PATH)
    expect(sent).toHaveLength(1)
    expect(sent[0].body).toEqual({ items: [{ id: 'acme', version: 'v-acme' }] })
    expect(await requestsTo('/api/applications')).toHaveLength(2)
  })

  it('CloseStale_OneConflicts_ShowsTheConflictAlertAndReloads', async () => {
    server.use(
      http.post(CLOSE_PATH, () =>
        HttpResponse.json({
          closed: 1,
          results: [
            { id: 'acme', outcome: 'closed' },
            { id: 'globex', outcome: 'conflict', error: 'changed on disk' },
          ],
        }),
      ),
    )
    const { user } = show()

    await user.click(await screen.findByRole('button', { name: 'Close stale Applications (2)' }))
    await user.click(await screen.findByRole('button', { name: 'Close 2 as no response' }))

    expect(await screen.findByText('This Application changed on disk since you opened it.')).toBeInTheDocument()
    expect(await requestsTo('/api/applications')).toHaveLength(2)
  })

  it('CloseStale_NothingStale_OffersNoAction', async () => {
    show(applicationGroups({ sent: [listingSummaryWithApplication({ id: 'initech', company: 'Initech' }, { status: 'sent' })] }))

    await screen.findByRole('link', { name: 'Initech' })
    expect(screen.queryByRole('button', { name: /Close stale/ })).not.toBeInTheDocument()
  })
})
