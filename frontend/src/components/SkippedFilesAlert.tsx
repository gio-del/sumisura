// SkippedFilesAlert names the files a list had to leave out, and why.
export default function SkippedFilesAlert({ problems }: { problems: { file: string; reason: string }[] }) {
  if (problems.length === 0) return null
  const one = problems.length === 1
  return (
    <div role="alert" className="mb-4 rounded-md border border-destructive/50 p-3 text-sm break-words">
      <p className="mb-1 font-medium text-destructive">
        {one ? '1 file could not be read' : `${problems.length} files could not be read`} and {one ? 'is' : 'are'} left
        out of this list. Fix {one ? 'it' : 'them'} by hand; nothing was changed.
      </p>
      <ul className="mb-0 list-disc pl-5">
        {problems.map((p) => (
          <li key={`${p.file}: ${p.reason}`}>
            <code>{p.file}</code>: {p.reason}
          </li>
        ))}
      </ul>
    </div>
  )
}
