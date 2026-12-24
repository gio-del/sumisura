import { describe, expect, it } from 'vitest'
import { screen } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import SnippetsListPage from '@/pages/SnippetsListPage'
import { renderPage } from '@/test/render'
import { server } from '@/test/server'

describe('SnippetsListPage', () => {
  it('SnippetsListPage_BrokenFile_IsNamedWithItsReasonBesideTheOthers', async () => {
    server.use(
      http.get('/api/master-data/cover-letter-snippets', () =>
        HttpResponse.json([{ id: 'closing', kind: 'closing', tags: [], body: 'Thanks for reading.' }]),
      ),
      http.get('/api/master-data/snippet-problems', () =>
        HttpResponse.json([{ file: 'cover-letter-snippets/opening.md', reason: 'yaml: line 1: oops' }]),
      ),
    )
    renderPage(<SnippetsListPage />, { at: '/snippets', pattern: '/snippets' })

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('cover-letter-snippets/opening.md')
    expect(alert).toHaveTextContent('yaml: line 1: oops')
    expect(await screen.findByRole('link', { name: 'closing' })).toBeInTheDocument()
  })
})
