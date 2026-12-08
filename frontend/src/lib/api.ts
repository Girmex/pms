export interface PaginationMeta {
  page: number;
  per_page: number;
  total: number;
  total_pages: number;
}

export const DEFAULT_PAGE_SIZE = 10;
export const PAGE_SIZE_OPTIONS = [5, 10, 25, 50, 100] as const;

export interface ApiResponse<T = unknown> {
  error: boolean;
  message: string;
  data: T;
  pagination?: PaginationMeta;
  summary?: Record<string, number>;
}

export async function apiFetch<T = unknown>(
  url: string,
  options: RequestInit = {}
): Promise<ApiResponse<T>> {
  const isFormData =
    typeof FormData !== "undefined" && options.body instanceof FormData;
  const headers: Record<string, string> = {
    ...(isFormData ? {} : { "Content-Type": "application/json" }),
    ...((options.headers as Record<string, string>) || {}),
  };

  const res = await fetch(url, {
    ...options,
    headers,
    credentials: "include",
  });

  const text = await res.text();
  let parsed: ApiResponse<T>;
  try {
    parsed = JSON.parse(text);
  } catch {
    throw new Error(text || `HTTP ${res.status}`);
  }

  if (!res.ok || parsed.error) {
    throw new Error(parsed.message || `Request failed (${res.status})`);
  }
  return parsed;
}

export function formatCurrency(amount: number | string, symbol = "Br "): string {
  const num = Number(amount || 0);
  return `${symbol}${num.toLocaleString(undefined, {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

export function formatDateTimeStr(val?: string | null): string {
  if (!val) return "-";
  const d = new Date(val);
  if (isNaN(d.getTime())) return val;
  return d.toLocaleString();
}

export async function downloadExcel(
  baseUrl: string,
  params?: URLSearchParams,
  lang?: string,
  fallbackFilename = "export.xlsx"
): Promise<void> {
  const qs = new URLSearchParams(params ? params.toString() : "");
  qs.delete("page");
  qs.delete("per_page");
  if (lang && !qs.get("lang")) {
    qs.set("lang", lang);
  }
  const query = qs.toString();
  const url = query
    ? `${baseUrl}${baseUrl.includes("?") ? "&" : "?"}${query}`
    : baseUrl;

  const res = await fetch(url, { credentials: "include" });
  if (!res.ok) {
    let msg = `HTTP ${res.status}`;
    try {
      const data = await res.json();
      if (data?.message) msg = data.message;
    } catch {
      // ignore non-JSON error body
    }
    throw new Error(msg);
  }

  let filename = fallbackFilename;
  const cd = res.headers.get("content-disposition") || "";
  const match = cd.match(/filename\*?=(?:UTF-8''|")?([^";\n]+)"?/i);
  if (match && match[1]) {
    filename = decodeURIComponent(match[1].replace(/"/g, "").trim());
  }

  const blob = await res.blob();
  const objectUrl = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = objectUrl;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
}
