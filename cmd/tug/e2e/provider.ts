import { randomUUID } from 'node:crypto'
import { createServer, type Server } from 'node:http'
import { providerPort } from './apps'

// provider is the site people log in with, which the suite runs itself:
// the apps are set up with it as their google provider, so their
// "Continue with Google" leads here. It does what a real provider does,
// and nothing more: /authorize is a page that asks the person, as
// Google's is, and sends the browser back to the app with a code, or with
// error=access_denied for Cancel, and /token swaps that code for an
// id_token whose claims say who logged in. What the page's fields say is
// who that is, so each test logs in as whoever it likes.

// granted is what an /authorize said yes to, by the code it sent back.
const granted = new Map<string, { email: string; name: string; verified: boolean }>()

export async function startProvider(): Promise<{ stop: () => Promise<void> }> {
  const server = createServer(async (req, res) => {
    const url = new URL(req.url ?? '/', `http://127.0.0.1:${providerPort}`)
    if (url.pathname === '/authorize' && req.method === 'GET') {
      // A real provider only sends the browser back to an address the app
      // registered with it; this one takes the app's word for it.
      res.writeHead(200, { 'content-type': 'text/html; charset=utf-8' })
      res.end(page(url.searchParams.get('redirect_uri') ?? '', url.searchParams.get('state') ?? ''))
      return
    }
    if (url.pathname === '/authorize' && req.method === 'POST') {
      const form = new URLSearchParams(await body(req))
      const back = new URL(form.get('redirect_uri') ?? '')
      back.searchParams.set('state', form.get('state') ?? '')
      if (form.get('deny')) {
        back.searchParams.set('error', 'access_denied')
      } else {
        const code = randomUUID()
        granted.set(code, {
          email: form.get('email') ?? '',
          name: form.get('name') ?? '',
          verified: form.get('verified') === 'on',
        })
        back.searchParams.set('code', code)
      }
      res.writeHead(302, { location: back.toString() })
      res.end()
      return
    }
    if (url.pathname === '/token' && req.method === 'POST') {
      const form = new URLSearchParams(await body(req))
      const who = granted.get(form.get('code') ?? '')
      granted.delete(form.get('code') ?? '') // a code is swapped once
      if (!who) {
        res.writeHead(400, { 'content-type': 'application/json' })
        res.end(JSON.stringify({ error: 'invalid_grant' }))
        return
      }
      // The identity is in the id_token, as it is with OpenID Connect:
      // the app reads its claims and leaves its signature, the token
      // having come straight back from here. The subject is the
      // provider's own name for the person, the same at every login.
      const claims = {
        sub: `sub-${who.email}`,
        email: who.email,
        email_verified: who.verified,
        name: who.name,
      }
      const token = `header.${Buffer.from(JSON.stringify(claims)).toString('base64url')}.signature`
      res.writeHead(200, { 'content-type': 'application/json' })
      res.end(JSON.stringify({ access_token: 'a-token', token_type: 'Bearer', id_token: token }))
      return
    }
    res.writeHead(404)
    res.end()
  })
  await new Promise<void>((ready) => server.listen(providerPort, '127.0.0.1', ready))
  return { stop: () => stop(server) }
}

// page is what the provider asks the person on, as Google's page asks
// them: who they are, and whether to go on at all.
function page(redirect: string, state: string): string {
  return `<!doctype html>
<html lang="en">
  <head><meta charset="utf-8" /><title>Sign in</title></head>
  <body>
    <h1>Sign in to continue</h1>
    <form method="post" action="/authorize">
      <input type="hidden" name="redirect_uri" value="${escaped(redirect)}" />
      <input type="hidden" name="state" value="${escaped(state)}" />
      <p><label for="email">Email</label> <input id="email" name="email" /></p>
      <p><label for="name">Name</label> <input id="name" name="name" /></p>
      <p><label for="verified">Verified</label> <input id="verified" type="checkbox" name="verified" checked /></p>
      <button type="submit" name="allow" value="1">Continue</button>
      <button type="submit" name="deny" value="1">Cancel</button>
    </form>
  </body>
</html>`
}

function escaped(s: string): string {
  return s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;')
}

async function body(req: { [Symbol.asyncIterator](): AsyncIterableIterator<Buffer> }): Promise<string> {
  let read = ''
  for await (const chunk of req) {
    read += chunk
  }
  return read
}

async function stop(server: Server) {
  await new Promise<void>((closed) => server.close(() => closed()))
}
