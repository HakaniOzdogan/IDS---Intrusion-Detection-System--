const BASE = '/api'

async function get(path) {
  const res = await fetch(`${BASE}${path}`)
  if (!res.ok) {
    throw new Error(`API error ${res.status} on ${path}`)
  }
  return res.json()
}

export const api = {
  getStatus: () => get('/status'),
  getEvents: () => get('/events'),
  getAlerts: () => get('/alerts'),
  getRules: () => get('/rules'),
  streamEvents(onEvent) {
    const source = new EventSource(`${BASE}/events/stream`)
    source.onmessage = (msg) => {
      try {
        onEvent(JSON.parse(msg.data))
      } catch (err) {
        console.error('failed to parse SSE event', err)
      }
    }
    return () => source.close()
  },
}
