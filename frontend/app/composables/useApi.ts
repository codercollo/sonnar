import type { Ref } from "vue";
import type { ApiErrorDetail, ApiErrorResponse } from "~/types/api";

export class ApiClientError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fields?: Record<string, string>;

  constructor(status: number, detail: ApiErrorDetail) {
    super(detail.message);
    this.name = "ApiClientError";
    this.status = status;
    this.code = detail.code;
    this.fields = detail.fields;
  }
}

export interface RequestOptions {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  query?: Record<string, string | number | boolean | undefined>;
  body?: Record<string, unknown>;
  headers?: Record<string, string>;
  idempotencyKey?: string;
  responseType?: "json" | "text" | "blob";
  skipAuthClearOn401?: boolean;
}

export function useApi() {
  const config = useRuntimeConfig();
  // Cookie-backed token keeps client nav, SSR, and reloads aligned until backend /auth/refresh exists.
  const tokenCookie = useCookie<string | null>("sonnar.auth.token", {
    default: () => null,
    sameSite: "lax",
    path: "/",
  });
  const authToken = tokenCookie as Ref<string | null>;

  const baseUrl = String(config.public.apiBaseUrl || "").replace(/\/+$/, "");

  function buildUrl(path: string, query?: RequestOptions["query"]): string {
    const normalizedPath = path.startsWith("/") ? path : `/${path}`;
    const origin = import.meta.client
      ? window.location.origin
      : "http://127.0.0.1:3000";
    const url = new URL(`${baseUrl}${normalizedPath}`, origin);
    if (query) {
      for (const [k, v] of Object.entries(query)) {
        if (v !== undefined && v !== "") {
          url.searchParams.set(k, String(v));
        }
      }
    }
    return baseUrl ? url.toString() : `${url.pathname}${url.search}`;
  }

  async function request<T>(
    path: string,
    opts: RequestOptions = {},
  ): Promise<T> {
    const headers: Record<string, string> = {
      Accept:
        opts.responseType === "text"
          ? "text/csv,text/plain,*/*"
          : "application/json",
      ...opts.headers,
    };

    if (authToken.value) {
      headers.Authorization = `Bearer ${authToken.value}`;
    }
    if (opts.idempotencyKey) {
      headers["Idempotency-Key"] = opts.idempotencyKey;
    }

    let payload: BodyInit | undefined;
    if (opts.body !== undefined) {
      if (
        Array.isArray(opts.body) ||
        typeof opts.body !== "object" ||
        opts.body === null
      ) {
        throw new ApiClientError(400, {
          code: "invalid_body",
          message: "Request body must be a single JSON object",
        });
      }
      headers["Content-Type"] = "application/json";
      payload = JSON.stringify(opts.body);
    }

    const res = await fetch(buildUrl(path, opts.query), {
      method: opts.method ?? "GET",
      credentials: "include",
      headers,
      body: payload,
    });

    if (!res.ok) {
      let detail: ApiErrorDetail = {
        code: `http_${res.status}`,
        message: res.statusText || "Request failed",
      };
      try {
        const parsed = (await res.json()) as Partial<ApiErrorResponse>;
        if (parsed.error?.code && parsed.error?.message) {
          detail = parsed.error;
        }
      } catch {
        // Non-JSON error body; keep fallback detail.
      }

      if (
        res.status === 401 &&
        path !== "/auth/login" &&
        !opts.skipAuthClearOn401
      ) {
        authToken.value = null;
      }

      throw new ApiClientError(res.status, detail);
    }

    if (res.status === 204) {
      return undefined as T;
    }
    if (opts.responseType === "text") {
      return (await res.text()) as T;
    }
    if (opts.responseType === "blob") {
      return (await res.blob()) as T;
    }

    const contentType = res.headers.get("content-type") ?? "";
    if (!contentType.includes("application/json")) {
      throw new ApiClientError(res.status, {
        code: "invalid_content_type",
        message: `Expected JSON from ${path}, got ${contentType || "text/plain"}`,
      });
    }

    const text = await res.text();
    if (!text) {
      return undefined as T;
    }
    return JSON.parse(text) as T;
  }

  return { request, authToken };
}
