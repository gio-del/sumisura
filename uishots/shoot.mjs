// Captures the app's pages with a headless chromium, driven over the DevTools
// protocol, for ./ui-shots: node shoot.mjs BASE_URL OUTDIR PROFILE_DIR
import { spawn } from 'node:child_process'
import { readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'

const [base, out, profile] = process.argv.slice(2)

// [file name, path, the list that must be populated]
const pages = [
  ['today', '/'],
  ['jobs', '/jobs', '/api/job-listings'],
  ['job', '/jobs/job-6'],
  ['applications', '/applications', '/api/applications'],
  ['inbox', '/inbox', '/api/pending-captures'],
  ['generate', '/jobs/job-6/generate'],
  ['generations', '/generations', '/api/generations'],
  ['entries', '/entries', '/api/master-data/entries'],
  ['entry', '/entries/experience/entry-1'],
  ['stats', '/stats'],
  ['offers', '/offers'],
  ['profile', '/profile'],
]
// Phone first. 390 wide is near enough to 405 that it is taken in light only.
const sizes = [
  { width: 405, height: 909, scale: 2.2, mobile: true, themes: ['light', 'dark'] },
  { width: 390, height: 844, scale: 1, mobile: true, themes: ['light'] },
  { width: 1280, height: 800, scale: 1, mobile: false, themes: ['light', 'dark'] },
]

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms))
async function until(what, check) {
  for (let i = 0; i < 300; i++) {
    const value = await check()
    if (value) return value
    await sleep(100)
  }
  throw new Error(`timed out waiting for ${what}`)
}

await until('the backend', () => fetch(`${base}/api/healthz`).then((r) => r.ok, () => false))

// A record the backend cannot read would silently leave a page half empty.
const json = async (path) => (await fetch(base + path)).json()
const problems = []
for (const path of ['/api/tracking/problems', '/api/master-data/entries/problems', '/api/pending-captures/problems']) {
  const found = await json(path)
  if (found.length) problems.push(...found)
}
if (problems.length) throw new Error(`unreadable seed records: ${JSON.stringify(problems)}`)
for (const [name, , list] of pages) {
  if (!list) continue
  const body = await json(list)
  // Applications come grouped by Status, with a total.
  if (!((body.total ?? body.length) >= 20)) throw new Error(`${name}: ${list} has fewer than 20 items`)
}

const chromium = spawn('chromium', [
  '--headless=new', '--no-sandbox', '--disable-gpu', '--disable-dev-shm-usage', '--hide-scrollbars',
  '--no-first-run', '--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1',
  '--remote-debugging-port=0', `--user-data-dir=${profile}`, 'about:blank',
], { stdio: 'ignore' })

try {
  const port = await until('chromium', () => {
    try {
      return readFileSync(join(profile, 'DevToolsActivePort'), 'utf8').split('\n')[0]
    } catch {
      return null
    }
  })
  const target = await until('a chromium tab', async () =>
    (await (await fetch(`http://127.0.0.1:${port}/json/list`)).json()).find((t) => t.type === 'page'))

  const socket = new WebSocket(target.webSocketDebuggerUrl)
  await new Promise((resolve, reject) => {
    socket.onopen = resolve
    socket.onerror = reject
  })

  let nextId = 0
  const waiting = new Map()
  const inFlight = new Set()
  let failed = []
  let lastActivity = 0
  socket.onmessage = ({ data }) => {
    const message = JSON.parse(data)
    if (message.id) {
      const { resolve, reject } = waiting.get(message.id)
      waiting.delete(message.id)
      return message.error ? reject(new Error(message.error.message)) : resolve(message.result)
    }
    const { method, params } = message
    if (!method.startsWith('Network.')) return
    lastActivity = Date.now()
    if (method === 'Network.requestWillBeSent') inFlight.add(params.requestId)
    if (method === 'Network.loadingFinished' || method === 'Network.loadingFailed') inFlight.delete(params.requestId)
    if (method === 'Network.responseReceived' && params.response.status >= 500) {
      failed.push(`${params.response.status} ${params.response.url}`)
    }
  }
  const send = (method, params = {}) =>
    new Promise((resolve, reject) => {
      waiting.set(++nextId, { resolve, reject })
      socket.send(JSON.stringify({ id: nextId, method, params }))
    })

  await send('Page.enable')
  await send('Network.enable')

  for (const size of sizes) {
    await send('Emulation.setDeviceMetricsOverride', {
      width: size.width, height: size.height, deviceScaleFactor: size.scale, mobile: size.mobile,
    })
    await send('Emulation.setTouchEmulationEnabled', { enabled: size.mobile })
    for (const theme of size.themes) {
      await send('Emulation.setEmulatedMedia', {
        features: [{ name: 'prefers-color-scheme', value: theme }, { name: 'prefers-reduced-motion', value: 'reduce' }],
      })
      for (const [name, path] of pages) {
        failed = []
        inFlight.clear()
        lastActivity = Date.now()
        await send('Page.navigate', { url: base + path })
        await until(`${path} to settle`, () => inFlight.size === 0 && Date.now() - lastActivity > 500)
        await send('Runtime.evaluate', { expression: 'document.fonts.ready.then(() => true)', awaitPromise: true })
        if (failed.length) throw new Error(`${path}: ${failed.join(', ')}`)
        const { data } = await send('Page.captureScreenshot', { format: 'png' })
        const file = `${name}-${Math.round(size.width * size.scale)}-${theme}.png`
        writeFileSync(join(out, file), Buffer.from(data, 'base64'))
        console.log(file)
      }
    }
  }
  socket.close()
} finally {
  chromium.kill()
}
