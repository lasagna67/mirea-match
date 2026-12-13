import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { request } from 'node:http'
import { createServer } from 'node:https'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const httpsOrigin = 'https://localhost:4179'
const fixtureOrigin = 'http://localhost:4174'
const directory = mkdtempSync(join(tmpdir(), 'matcher-e2e-tls-'))

function createCertificate() {
  const key = join(directory, 'key.pem')
  const cert = join(directory, 'cert.pem')
  try {
    execFileSync(
      'openssl',
      [
        'req',
        '-x509',
        '-newkey',
        'rsa:2048',
        '-nodes',
        '-days',
        '1',
        '-subj',
        '/CN=localhost',
        '-addext',
        'subjectAltName=DNS:localhost',
        '-keyout',
        key,
        '-out',
        cert,
      ],
      { stdio: 'ignore' },
    )
    return { key: readFileSync(key), cert: readFileSync(cert) }
  } finally {
    rmSync(directory, { force: true, recursive: true })
  }
}

// WebKit requires TLS for the fixture's Secure session cookies.
createServer(createCertificate(), (incoming, outgoing) => {
  const headers = { ...incoming.headers, host: new URL(fixtureOrigin).host }
  if (headers.origin === httpsOrigin) headers.origin = fixtureOrigin
  const upstream = request(
    fixtureOrigin,
    { method: incoming.method, path: incoming.url, headers },
    (response) => {
      outgoing.writeHead(response.statusCode, response.headers)
      response.pipe(outgoing)
    },
  )
  upstream.on('error', () => {
    if (!outgoing.headersSent) outgoing.writeHead(502)
    outgoing.end()
  })
  incoming.pipe(upstream)
}).listen(4179, 'localhost')
