import { randomUUID } from 'node:crypto'

const reports = new Map()
const transitions = {
  OPEN: ['IN_REVIEW', 'RESOLVED', 'DISMISSED'],
  IN_REVIEW: ['RESOLVED', 'DISMISSED'],
  RESOLVED: [],
  DISMISSED: [],
}

export async function handleReports(request, response, context) {
  const { pathname, searchParams, account, parseBody, send, failure } = context
  const adminRoute = /^\/api\/v1\/admin\/reports(?:\/([^/]+))?$/.exec(pathname)
  if (pathname !== '/api/v1/reports' && !adminRoute) return false

  const cohort = account.email.match(/^events-\w+-([a-z0-9-]+)@example\.test$/)?.[1]
  if (!cohort || request.headers['x-demo-role']) {
    failure(response, 403, 'FORBIDDEN')
    return true
  }
  if (!reports.has(cohort)) reports.set(cohort, new Map())
  const queue = reports.get(cohort)
  const { method } = request

  if (method === 'POST' && !adminRoute) {
    const { targetUserId, reasonCode, description } = await parseBody(request)
    if (
      !/^[a-f0-9-]{36}$/i.test(targetUserId) ||
      targetUserId === account.userId ||
      !['spam', 'insult', 'fake_profile', 'inappropriate_content', 'other'].includes(reasonCode) ||
      (description !== undefined && [...description].length > 1000)
    ) {
      failure(response, 422, 'VALIDATION_FAILED')
    } else {
      const reportId = randomUUID()
      const createdAt = new Date().toISOString()
      const receipt = { reportId, status: 'OPEN', createdAt }
      queue.set(reportId, {
        ...receipt,
        reporterUserId: account.userId,
        targetUserId,
        reasonCode,
        description,
        updatedAt: createdAt,
      })
      send(response, 201, receipt)
    }
  } else if (adminRoute && !account.roles.includes('ADMIN')) {
    failure(response, 403, 'FORBIDDEN')
  } else if (adminRoute && method === 'GET' && !adminRoute[1]) {
    const status = searchParams.get('status')
    const cursor = searchParams.get('cursor')
    const sorted = [...queue.values()].reverse()
    const offset = cursor ? sorted.findIndex(({ reportId }) => cursor === `after+${reportId}`) : -1
    const [item, extra] = sorted
      .slice(offset + 1)
      .filter((report) => !status || report.status === status)
    send(response, 200, {
      items: item ? [item] : [],
      nextCursor: extra ? `after+${item.reportId}` : null,
    })
  } else if (adminRoute?.[1] && queue.has(adminRoute[1])) {
    const report = queue.get(adminRoute[1])
    if (method === 'GET') {
      send(response, 200, report)
    } else if (method === 'PATCH') {
      const body = await parseBody(request)
      if (Object.keys(body).length !== 1 || !Object.hasOwn(transitions, body.status)) {
        failure(response, 422, 'VALIDATION_FAILED')
      } else if (
        report.status !== body.status &&
        !transitions[report.status].includes(body.status)
      ) {
        failure(response, 409, 'CONFLICT')
      } else {
        if (report.status !== body.status) {
          report.status = body.status
          report.updatedAt = new Date().toISOString()
        }
        send(response, 200, report)
      }
    } else failure(response, 404, 'NOT_FOUND')
  } else failure(response, 404, 'NOT_FOUND')

  return true
}
