import { render, screen } from '@testing-library/react'
import { http, HttpResponse } from 'msw'
import { describe, expect, it } from 'vitest'
import { server } from '@/test/server'
import RecordProblems from './RecordProblems'

describe('RecordProblems', () => {
  it('names each skipped file and why', async () => {
    server.use(
      http.get('/api/tracking/problems', () =>
        HttpResponse.json([
          { file: 'jobs/broken.md', reason: 'missing frontmatter delimiter' },
          { file: 'jobs/alone.md', reason: 'no Application file' },
        ]),
      ),
    )
    render(<RecordProblems />)
    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('2 files could not be read')
    expect(alert).toHaveTextContent('jobs/broken.md: missing frontmatter delimiter')
    expect(alert).toHaveTextContent('jobs/alone.md: no Application file')
  })
})
