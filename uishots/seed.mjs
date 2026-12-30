// Writes invented Master Data, Job Listings, Applications, Pending Captures
// and Generations under ROOT, for ./ui-shots. Nothing here is real. Frontmatter
// is written as JSON, which is valid YAML.
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const root = process.argv[2]
const data = join(root, 'data')

function write(path, content) {
  mkdirSync(join(path, '..'), { recursive: true })
  writeFileSync(path, content)
}
const markdown = (path, front, body) =>
  write(join(data, path), `---\n${JSON.stringify(front, null, 2)}\n---\n\n${body}\n`)

const now = Date.now()
const at = (days) => new Date(now + days * 86_400_000).toISOString().replace(/\.\d+Z$/, 'Z')
const day = (days) => at(days).slice(0, 10)
const pick = (list, i) => list[i % list.length]

const longWord = 'Donaudampfschifffahrtsgesellschaftskapitaensmuetzenhersteller'
const companies = [
  'Northwind Analytics', 'Larkspur Robotics', 'Meridian Health Systems', 'Cobalt Freight',
  longWord, 'Juniper & Vale Consulting', 'Tidewater Energy Cooperative', 'Quillfeather Media',
  'Halcyon Payments', 'Brightmoor Labs', 'Saffron Mobility', 'Ironwood Insurance Group',
  'Pelagic Data', 'Vantablue Studios', 'Orchard Street Bank', 'Kestrel Aerospace',
  'Mossbank Retail', 'Lumen Grid', 'Palisade Security', 'Fernhollow Education',
  'Copperline Logistics', 'Silverbirch AI', 'Harbourlight Travel', 'Wrenfield Foods',
]
const titles = [
  'Senior Data Engineer, Streaming Platform', 'AI Engineer (LLM Applications and Agent Infrastructure)',
  'Backend Engineer', 'Staff Software Engineer, Developer Experience and Internal Tooling',
  'Machine Learning Platform Engineer', 'Data Engineer', 'Solutions Architect, Cloud Data Warehousing',
  'Full-Stack Engineer, Payments',
]
const locations = ['Milan, Italy (hybrid)', 'Remote, Europe', 'Berlin, Germany', 'Amsterdam, Netherlands', '']
const statuses = ['saved', 'saved', 'tailoring', 'sent', 'sent', 'interviewing', 'rejected', 'offer', 'withdrawn']
const tags = ['Python', 'Go', 'AWS', 'Kafka', 'Kubernetes', 'PostgreSQL', 'React', 'LLM', 'Spark', 'Terraform']

const description = (title, company) => `## About the role

${company} is looking for a ${title} to design and run the services behind our product.

- Build data pipelines in Python and Go on AWS.
- Operate Kafka, PostgreSQL and Kubernetes in production.
- Work with product teams on LLM features, from prototype to rollout.

## What we offer

A salary of 55,000 to 70,000 EUR, a learning budget and flexible hours.`

write(join(data, 'profile.yaml'), JSON.stringify({
  name: 'Robin Sample', location: 'Example City, Country', email: 'robin.sample@example.com',
  phone: '+1 555 0100', linkedin: 'robin-sample', github: 'robin-sample', headline: 'Data Engineer',
  summary: 'Data engineer in consulting, building data platforms and LLM features for enterprise clients.',
  education: [{ degree: 'MSc', institution: 'Example University', program: 'Computer Science and Engineering', start: '2022', end: '2024-04', courses: ['Distributed Systems', 'Databases', 'Machine Learning'] }],
  certifications: [{ title: 'Example Certification (Associate level)', issuer: 'Example Cloud Provider', date: '2025-03' }],
  publications: [{ title: 'Example Paper: A Study of Something Interesting in Streaming Systems', authors: 'Robin Sample, Sam Sample', venue: 'Example Conference 2025' }],
  awards: [{ title: 'Example Award (Example University, 2020)', description: 'One line describing the award and why it was given.' }],
  activities: [{ title: 'Example Activity (2019-2023)', description: 'One line describing the activity.' }],
  languages: [{ name: 'English', level: 'Native' }, { name: 'Italian', level: 'Professional working proficiency' }],
}, null, 2))

const entryIds = []
for (let i = 0; i < 22; i++) {
  const project = i % 4 === 3
  const id = `${project ? 'projects' : 'experience'}/entry-${i + 1}`
  entryIds.push(id)
  const front = project
    ? { name: i === 3 ? longWord : `Side project: ${pick(titles, i)} toolkit`, start: '2022', end: '2023', tags: [pick(tags, i), pick(tags, i + 3)] }
    : {
        employer: 'Example Consulting S.p.A.', kind: 'consultancy', role: pick(titles, i),
        client: i === 4 ? longWord : `Example Client ${i + 1}`, location: 'Example City',
        start: `${2024 - (i % 5)}-0${1 + (i % 9)}`, end: i < 2 ? null : `${2025 - (i % 4)}-11`,
        tags: [pick(tags, i), pick(tags, i + 1), pick(tags, i + 4), pick(tags, i + 7)],
      }
  markdown(`${id}.md`, front, [
    '- Designed and built a data platform that ingests events from several business systems, with a focus on data quality.',
    '- Cut the nightly batch from four hours to thirty-five minutes by rewriting its slowest stages.',
  ].join('\n'))
}

for (const [i, kind] of ['opening', 'motivation', 'closing'].entries()) {
  markdown(`cover-letter-snippets/${kind}.md`, { kind, lang: 'en', tags: [pick(tags, i)] },
    'I am writing to apply for this role. I design and build data platforms for enterprise clients, with a focus on reliability and governance.')
}

for (let i = 0; i < 24; i++) {
  const company = companies[i]
  const title = pick(titles, i)
  const id = `job-${i + 1}`
  const status = pick(statuses, i)
  const savedDaysAgo = 2 + i * 3
  markdown(`jobs/${id}.md`, {
    schemaVersion: 4, title, company, location: pick(locations, i),
    url: `https://jobs.example.com/${id}`, source: 'manual', savedAt: at(-savedDaysAgo),
    ral: i % 5 === 4 ? { source: 'n/a' } : { min: 45000 + (i % 6) * 5000, max: 60000 + (i % 6) * 5000, currency: 'EUR', source: i % 3 ? 'stated' : 'estimated' },
    freshnessStatus: pick(['live', 'live', 'not-yet-checked', 'unreachable', 'unknown'], i),
    priority: pick(['high', '', 'medium', '', 'low'], i) || undefined,
  }, description(title, company))

  const updated = -Math.floor(savedDaysAgo / 2)
  // The statuses passed through, so the funnel's conversion rates make sense.
  const funnel = ['saved', 'tailoring', 'sent', 'interviewing', 'offer']
  const passed = funnel.includes(status)
    ? funnel.slice(0, funnel.indexOf(status) + 1)
    : ['saved', 'tailoring', 'sent', status]
  const history = passed.map((s, step) => ({
    status: s,
    changedAt: at(step === 0 ? -savedDaysAgo : updated - (passed.length - 1 - step) / 10),
  }))

  // All but two Applications carry one Generation, with stand-in PDFs.
  const generations = []
  if (i < 22) {
    const slug = `${id}-20260101-${String(100000 + i)}`
    write(join(root, 'output', slug, 'cv.pdf'), '%PDF-1.4\n')
    write(join(root, 'output', slug, 'cover-letter.pdf'), '%PDF-1.4\n')
    generations.push({
      schemaVersion: 4, slug, createdat: at(updated), cvpath: `output/${slug}/cv.pdf`,
      coverletterpath: `output/${slug}/cover-letter.pdf`, language: 'en',
      entryids: entryIds.slice(i % 10, (i % 10) + 4),
      usage: { inputtokens: 12000 + i * 310, outputtokens: 1800 + i * 40, estimatedcostusd: 0.06 + i * 0.002 },
    })
  }

  markdown(`applications/${id}.md`, {
    schemaVersion: 4, jobListingId: id, status, statusUpdatedAt: at(updated),
    method: i % 3 === 0 ? { kind: 'email', value: 'careers@example.com' } : { kind: pick(['portal', 'easy_apply', 'unresolved'], i) },
    contacts: i % 4 === 1 ? [{ id: 'c1', name: 'Alex Recruiter', email: 'alex@example.com', role: 'recruiter' }] : [],
    followUpAt: i % 6 === 3 ? day((i % 3) - 1) : undefined,
    closeReason: status === 'rejected' ? 'rejected-after-screening' : undefined,
    interviews: status === 'interviewing' ? [{ at: `${day(2 + (i % 5))}T10:30`, note: 'Technical interview with the platform team', location: 'Video call' }] : [],
    notes: i % 4 === 1 ? [{ id: 'n1', createdAt: at(updated), body: 'Spoke with the recruiter; they expect an answer on the start date by next week.' }] : [],
    statusHistory: history, generations,
  }, '')
}

for (let i = 0; i < 21; i++) {
  const id = `url-${(i + 1).toString(16).padStart(12, '0')}`
  write(join(data, 'pending-captures', `${id}.json`), JSON.stringify({
    schemaVersion: 1, id, url: `https://careers.example.org/openings/${i === 1 ? longWord : i + 1}`,
    postingKey: `example:${i + 1}`, provider: '', title: pick(titles, i + 2), company: pick(companies, i + 5),
    savedAt: at(-i),
  }, null, 2))
}
