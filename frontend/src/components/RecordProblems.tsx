import { useEffect, useState } from 'react'
import { listRecordProblems } from '@/api/client'
import type { RecordProblem } from '@/api/types'
import SkippedFilesAlert from '@/components/SkippedFilesAlert'

// RecordProblems warns about the Job Listing and Application files the
// lists skipped.
export default function RecordProblems() {
  const [problems, setProblems] = useState<RecordProblem[]>([])
  useEffect(() => {
    // The warning is a bonus: a failing lookup must not hide the valid records.
    listRecordProblems()
      .then((p) => setProblems(p ?? []))
      .catch(() => setProblems([]))
  }, [])
  return <SkippedFilesAlert problems={problems} />
}
