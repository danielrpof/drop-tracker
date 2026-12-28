// k6 smoke/load test for the HTTP API. Needs a disposable instance with the
// passphrase gate off: it writes and deletes watchlist rows.
import http from 'k6/http';
import { check, group, sleep } from 'k6';
import exec from 'k6/execution';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const PROFILE = __ENV.PROFILE || 'smoke';

// Real MBIDs are UUIDs, so this prefix can never match real data.
const MBID_PREFIX = 'k6-';
const JSON_HEADERS = { 'Content-Type': 'application/json' };

const profiles = {
  smoke: { executor: 'constant-vus', vus: 3, duration: '30s' },
  load: {
    executor: 'ramping-vus',
    startVUs: 0,
    stages: [
      { duration: '30s', target: 10 },
      { duration: '1m', target: 25 },
      { duration: '30s', target: 0 },
    ],
    gracefulRampDown: '10s',
  },
};

if (!Object.prototype.hasOwnProperty.call(profiles, PROFILE)) {
  throw new Error(
    `unknown PROFILE "${PROFILE}"; valid profiles: ${Object.keys(profiles).join(', ')}`,
  );
}

export const options = {
  scenarios: { [PROFILE]: profiles[PROFILE] },
  thresholds: {
    'http_req_duration{kind:read}': ['p(95)<200'],
    http_req_failed: ['rate<0.01'],
    checks: ['rate==1.0'],
  },
};

function params(kind, name, headers) {
  return { headers, tags: { kind, name } };
}

function parsed(res) {
  try {
    return res.json();
  } catch (e) {
    return null;
  }
}

function get(path, kind) {
  return http.get(`${BASE_URL}${path}`, params(kind, `GET ${path}`));
}

function remove(id, kind) {
  return http.del(`${BASE_URL}/watchlist/${id}`, null, params(kind, 'DELETE /watchlist/{id}'));
}

// Removes entries left behind by this or an aborted earlier run.
function sweep(listRes) {
  const entries = listRes.status === 200 ? parsed(listRes) : null;
  if (!Array.isArray(entries)) {
    return;
  }
  entries
    .filter((entry) => String(entry.mbid).startsWith(MBID_PREFIX))
    .forEach((entry) => remove(entry.id, 'cleanup'));
}

export function setup() {
  const res = get('/watchlist', 'cleanup');
  if (res.status === 401) {
    exec.test.abort('the passphrase gate is on; unset INSTANCE_PASSPHRASE to run this test');
  }
  sweep(res);
}

export function teardown() {
  sweep(get('/watchlist', 'cleanup'));
}

// The artist search route is deliberately not exercised: it calls MusicBrainz
// and Deezer live.
function reads() {
  const isOK = (r) => r.status === 200;

  check(get('/health', 'read'), { 'GET /health is 200': isOK });
  check(get('/ready', 'read'), { 'GET /ready is 200': isOK });
  check(get('/watchlist', 'read'), {
    'GET /watchlist is 200': isOK,
    'GET /watchlist returns an array': (r) => Array.isArray(parsed(r)),
  });
  check(get('/events', 'read'), {
    'GET /events is 200': isOK,
    'GET /events returns an events array': (r) => Array.isArray(parsed(r)?.events),
  });
  check(get('/status', 'read'), { 'GET /status is 200': isOK });
}

function writeFlow() {
  // Supplying image_url skips the add-time art matcher, so no external call.
  // One fixed mbid per VU keeps the artist rows bounded.
  const created = http.post(
    `${BASE_URL}/watchlist`,
    JSON.stringify({
      mbid: `${MBID_PREFIX}vu-${__VU}`,
      name: 'k6 load-test artist',
      image_url: 'https://example.invalid/k6.png',
    }),
    params('write', 'POST /watchlist', JSON_HEADERS),
  );
  const id = parsed(created)?.id;
  const ok = check(created, {
    'POST /watchlist is 201': (r) => r.status === 201,
    'POST /watchlist returns a numeric id': () => typeof id === 'number',
  });
  if (!ok) {
    return;
  }

  const patched = http.patch(
    `${BASE_URL}/watchlist/${id}`,
    JSON.stringify({ release_types: ['album', 'single'] }),
    params('write', 'PATCH /watchlist/{id}', JSON_HEADERS),
  );
  check(patched, {
    'PATCH /watchlist/{id} is 200': (r) => r.status === 200,
    'PATCH /watchlist/{id} applies release_types': (r) => {
      const types = parsed(r)?.release_types;
      return Array.isArray(types) && types.includes('album') && types.includes('single');
    },
  });

  check(remove(id, 'write'), { 'DELETE /watchlist/{id} is 204': (r) => r.status === 204 });
}

export default function () {
  group('reads', reads);
  group('write flow', writeFlow);
  sleep(1);
}
