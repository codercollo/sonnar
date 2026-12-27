const NAIROBI_TZ = "Africa/Nairobi";
const FORMULA_PREFIX = /^[=+\-@]/;

export function formatKes(amount: number): string {
  return `KES ${Math.trunc(amount).toLocaleString("en-KE")}`;
}

export function formatNairobiDate(isoOrDate: string): string {
  const date =
    isoOrDate.length === 10
      ? new Date(`${isoOrDate}T00:00:00Z`)
      : new Date(isoOrDate);
  if (Number.isNaN(date.getTime())) {
    return isoOrDate;
  }
  return new Intl.DateTimeFormat("en-KE", {
    timeZone: NAIROBI_TZ,
    year: "numeric",
    month: "short",
    day: "2-digit",
  }).format(date);
}

export function escapeCsvCell(
  value: string | number | boolean | null | undefined,
): string {
  const raw = value === null || value === undefined ? "" : String(value);
  const safe = FORMULA_PREFIX.test(raw) ? `'${raw}` : raw;
  if (/[",\n\r]/.test(safe)) {
    return `"${safe.replace(/"/g, '""')}"`;
  }
  return safe;
}
