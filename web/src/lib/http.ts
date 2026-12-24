// The one HTTP client the web server uses to call the backend services. It
// has no Next.js imports, so the proxy, Server Actions and server components
// can all use it.

export type Page<T> = {
  data: T[];
  meta: { page: number; per_page: number; total: number };
};

export type ApiError = {
  code: string;
  message: string;
  fields?: Record<string, string>;
};

/** A status of 0 means the service could not be reached. */
export type Result<T> = { ok: true; status: number; data: T } | { ok: false; status: number; error: ApiError };

export type RequestOptions = {
  method?: "GET" | "POST" | "PATCH" | "PUT" | "DELETE";
  /** JSON-encoded unless it is FormData, which is sent as multipart. */
  body?: unknown;
  token?: string;
  headers?: Record<string, string>;
};

export async function serviceRequest<T>(
  baseUrl: string,
  service: string,
  path: string,
  { method = "GET", body, token, headers }: RequestOptions = {},
): Promise<Result<T>> {
  const multipart = body instanceof FormData;
  let response: Response;
  try {
    response = await fetch(`${baseUrl}${path}`, {
      method,
      cache: "no-store",
      headers: {
        ...headers,
        ...(body !== undefined && !multipart && { "Content-Type": "application/json" }),
        ...(token && { Authorization: `Bearer ${token}` }),
      },
      body: body === undefined ? undefined : multipart ? body : JSON.stringify(body),
    });
  } catch {
    return { ok: false, status: 0, error: { code: "unreachable", message: `The ${service} service could not be reached` } };
  }

  if (response.status === 204) {
    return { ok: true, status: 204, data: undefined as T };
  }
  const payload: unknown = await response.json().catch(() => null);
  if (response.ok) {
    return { ok: true, status: response.status, data: payload as T };
  }
  const error = (payload as { error?: ApiError } | null)?.error;
  return {
    ok: false,
    status: response.status,
    error: error ?? { code: "unknown", message: `The ${service} service returned an unexpected response` },
  };
}

/** Fetches a file from a service as is, for a Route Handler or a Server Action to pass on. Null when the service cannot be reached. */
export async function serviceFile(baseUrl: string, path: string, token: string, headers: Record<string, string> = {}): Promise<Response | null> {
  try {
    return await fetch(`${baseUrl}${path}`, {
      cache: "no-store",
      headers: { ...headers, Authorization: `Bearer ${token}` },
    });
  } catch {
    return null;
  }
}
