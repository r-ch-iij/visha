const TOKEN_KEY = 'ticket_token'

export function getToken() {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token) {
  if (token) localStorage.setItem(TOKEN_KEY, token)
  else localStorage.removeItem(TOKEN_KEY)
}

async function request(method, path, body) {
  const headers = {}
  const token = getToken()
  if (token) headers['X-Access-Token'] = token
  if (body !== undefined) headers['Content-Type'] = 'application/json'

  let res
  try {
    res = await fetch('/api' + path, {
      method,
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    })
  } catch (e) {
    throw new Error('サーバーに接続できません')
  }

  let json = null
  try {
    json = await res.json()
  } catch (e) {
    /* ignore */
  }

  if (res.status === 401 || res.status === 403) {
    setToken(null)
    if (!location.pathname.startsWith('/login')) {
      location.href = '/login'
    }
    throw new Error(json?.message || '認証に失敗しました')
  }

  if (!res.ok || !json || json.success !== true) {
    throw new Error(json?.message || `リクエストに失敗しました (${res.status})`)
  }
  return json.data
}

export const api = {
  get: (path) => request('GET', path),
  post: (path, body) => request('POST', path, body),
  patch: (path, body) => request('PATCH', path, body),
  del: (path) => request('DELETE', path),
  upload: (path, formData) => uploadRequest(path, formData),
}

async function uploadRequest(path, formData) {
  const headers = {}
  const token = getToken()
  if (token) headers['X-Access-Token'] = token
  let res
  try {
    res = await fetch('/api' + path, {
      method: 'POST',
      headers,
      body: formData,
    })
  } catch (e) {
    throw new Error('サーバーに接続できません')
  }
  let json = null
  try {
    json = await res.json()
  } catch (e) {
    /* ignore */
  }
  if (res.status === 401 || res.status === 403) {
    setToken(null)
    if (!location.pathname.startsWith('/login')) {
      location.href = '/login'
    }
    throw new Error(json?.message || '認証に失敗しました')
  }
  if (!res.ok || !json || json.success !== true) {
    throw new Error(json?.message || `リクエストに失敗しました (${res.status})`)
  }
  return json.data
}

export function qs(params) {
  const sp = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '' && v !== false) sp.set(k, v)
  }
  const s = sp.toString()
  return s ? '?' + s : ''
}
