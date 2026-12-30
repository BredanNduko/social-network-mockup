const DEMO = process.env.NEXT_PUBLIC_DEMO === '1';
// Loaded like this so a normal build leaves the demo out.
const demo = process.env.NEXT_PUBLIC_DEMO === '1' ? require('../demo/server') : null;
const API_URL = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080';

export function mediaUrl(path) {
  if (!path) return '';
  if (DEMO) return path; // the demo keeps pictures as data URLs
  const filename = path.replace(/^backend\/uploads\//, '').replace(/^uploads\//, '');
  return `${API_URL}/uploads/${filename}`;
}

export class ApiError extends Error {
  constructor(code, message, status) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.status = status;
  }
}

async function request(path, options = {}) {
  if (DEMO) {
    return demo.demoRequest(path, options).catch((error) => {
      throw new ApiError(error.code || 'unknown_error', error.message, error.status);
    });
  }

  const isFormData = options.body instanceof FormData;

  const res = await fetch(`${API_URL}${path}`, {
    credentials: 'include',
    ...options,
    headers: isFormData
      ? options.headers
      : { 'Content-Type': 'application/json', ...options.headers },
  });

  let json = null;
  try {
    json = await res.json();
  } catch (_) {
    // No JSON body (e.g. 204 No Content) — leave json as null.
  }

  if (!res.ok) {
    const error = typeof json?.error === 'string'
      ? { code: 'request_error', message: json.error }
      : json?.error || { code: 'unknown_error', message: 'Something went wrong' };
    throw new ApiError(error.code, error.message, res.status);
  }

  return json;
}

export const api = {
  get: (path) => request(path, { method: 'GET' }),

  post: (path, body) =>
    request(path, {
      method: 'POST',
      body: body instanceof FormData ? body : JSON.stringify(body),
    }),

  patch: (path, body) =>
    request(path, {
      method: 'PATCH',
      body: body instanceof FormData ? body : JSON.stringify(body),
    }),

  delete: (path) => request(path, { method: 'DELETE' }),
};

export const apiFetch = (path, options = {}) => request(path, options);
