import http from 'k6/http';
import { check, fail } from 'k6';

const BASE_URL = (__ENV.BASE_URL || 'http://localhost:8080').replace(/\/+$/, '');
const SLOT_RPS = Number(__ENV.SLOT_RPS || 100);
const DURATION = __ENV.DURATION || '5m';
const PREALLOCATED_VUS = Number(__ENV.PREALLOCATED_VUS || 100);
const MAX_VUS = Number(__ENV.MAX_VUS || 250);
const ROOM_COUNT = Number(__ENV.ROOM_COUNT || 50);
const SCHEDULE_START_TIME = __ENV.SCHEDULE_START_TIME || '00:00';
const SCHEDULE_END_TIME = __ENV.SCHEDULE_END_TIME || '10:00';

export const options = {
  setupTimeout: '5m',
  scenarios: {
    list_slots_target_profile: {
      executor: 'constant-arrival-rate',
      exec: 'listAvailableSlots',
      rate: SLOT_RPS,
      timeUnit: '1s',
      duration: DURATION,
      preAllocatedVUs: PREALLOCATED_VUS,
      maxVUs: MAX_VUS,
    },
  },
  thresholds: {
    'http_req_failed{endpoint:slots_list}': ['rate<0.001'],
    'http_req_duration{endpoint:slots_list}': ['p(95)<200', 'p(99)<400'],
    'checks{endpoint:slots_list}': ['rate>0.999'],
  },
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
};

export function setup() {
  const adminToken = dummyLogin('admin');
  const userToken = dummyLogin('user');

  return {
    userToken,
    roomIds: createRoomsWithSchedules(
      adminToken,
      ROOM_COUNT,
      'k6-slots-hot-path',
      SCHEDULE_START_TIME,
      SCHEDULE_END_TIME,
    ),
    dates: nextDates(7),
  };
}

export function listAvailableSlots(data) {
  const roomId = data.roomIds[(__VU + __ITER) % data.roomIds.length];
  const date = data.dates[__ITER % data.dates.length];

  listSlots(data.userToken, roomId, date);
}

function dummyLogin(role) {
  const response = http.post(
    `${BASE_URL}/dummyLogin`,
    JSON.stringify({ role }),
    {
      headers: { 'Content-Type': 'application/json' },
      tags: { endpoint: 'dummy_login' },
    },
  );

  check(response, {
    'dummyLogin returned 200': (r) => r.status === 200,
  });

  const body = safeJSON(response);
  if (!body || !body.token) {
    fail(`dummyLogin failed for role=${role}: status=${response.status}, body=${response.body}`);
  }

  return body.token;
}

function createRoomsWithSchedules(adminToken, count, prefix, startTime, endTime) {
  const roomIds = [];

  for (let i = 0; i < count; i += 1) {
    const room = createRoom(adminToken, prefix, i);
    createSchedule(adminToken, room.id, startTime, endTime);
    roomIds.push(room.id);
  }

  return roomIds;
}

function createRoom(adminToken, prefix, index) {
  const response = http.post(
    `${BASE_URL}/rooms/create`,
    JSON.stringify({
      name: `${prefix}-${Date.now()}-${index}`,
      description: `Room created by k6 profile ${prefix}`,
      capacity: 8,
    }),
    {
      headers: authJSONHeaders(adminToken),
      tags: { endpoint: 'create_room' },
    },
  );

  const body = safeJSON(response);
  if (response.status !== 201 || !body || !body.room || !body.room.id) {
    fail(`createRoom failed: status=${response.status}, body=${response.body}`);
  }

  return body.room;
}

function createSchedule(adminToken, roomId, startTime, endTime) {
  const response = http.post(
    `${BASE_URL}/rooms/${roomId}/schedule/create`,
    JSON.stringify({
      daysOfWeek: [1, 2, 3, 4, 5, 6, 7],
      startTime,
      endTime,
    }),
    {
      headers: authJSONHeaders(adminToken),
      tags: { endpoint: 'create_schedule' },
    },
  );

  const body = safeJSON(response);
  if (response.status !== 201 || !body || !body.schedule || !body.schedule.id) {
    fail(`createSchedule failed for room=${roomId}: status=${response.status}, body=${response.body}`);
  }

  return body.schedule;
}

function listSlots(userToken, roomId, date) {
  const response = http.get(
    `${BASE_URL}/rooms/${roomId}/slots/list?date=${date}`,
    {
      headers: authHeaders(userToken),
      tags: { endpoint: 'slots_list' },
    },
  );

  const ok = check(response, {
    'slots/list returned 200': (r) => r.status === 200,
    'slots/list returned JSON': (r) => String(r.headers['Content-Type'] || '').includes('application/json'),
    'slots/list returned slots array': (r) => {
      const body = safeJSON(r);
      return body !== null && Array.isArray(body.slots);
    },
  }, { endpoint: 'slots_list' });

  if (!ok) {
    fail(`slots/list failed: status=${response.status}, body=${response.body}`);
  }

  return safeJSON(response).slots;
}

function nextDates(days) {
  const dates = [];
  const now = new Date();

  for (let offset = 1; offset <= days; offset += 1) {
    const date = new Date(Date.UTC(
      now.getUTCFullYear(),
      now.getUTCMonth(),
      now.getUTCDate() + offset,
      0,
      0,
      0,
      0,
    ));
    dates.push(date.toISOString().slice(0, 10));
  }

  return dates;
}

function authHeaders(token) {
  return {
    Authorization: `Bearer ${token}`,
  };
}

function authJSONHeaders(token) {
  return {
    Authorization: `Bearer ${token}`,
    'Content-Type': 'application/json',
  };
}

function safeJSON(response) {
  try {
    return response.json();
  } catch (_) {
    return null;
  }
}
