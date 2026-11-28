const idrFormatter = new Intl.NumberFormat("id-ID", {
  style: "currency",
  currency: "IDR",
  maximumFractionDigits: 0,
});

const exactDateFormatter = new Intl.DateTimeFormat("en-GB", {
  year: "numeric",
  month: "short",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  second: "2-digit",
  hour12: false,
});

export function formatIDR(amount: number): string {
  return idrFormatter.format(amount);
}

export function formatExactTimestamp(iso: string | null): string {
  if (!iso) {
    return "No recorded movement";
  }
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) {
    return iso;
  }
  return `${exactDateFormatter.format(date)} (${iso})`;
}

export function formatShortTimestamp(iso: string | null): string {
  if (!iso) {
    return "—";
  }
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) {
    return iso;
  }
  return exactDateFormatter.format(date);
}

export function formatRelativeTime(iso: string | null, nowMs = Date.now()): string {
  if (!iso) {
    return "Never";
  }
  const date = new Date(iso);
  const ts = date.getTime();
  if (Number.isNaN(ts)) {
    return iso;
  }

  const diffSec = Math.floor((nowMs - ts) / 1000);
  if (diffSec < 10) {
    return "Just now";
  }
  if (diffSec < 60) {
    return `${diffSec}s ago`;
  }
  const diffMin = Math.floor(diffSec / 60);
  if (diffMin < 60) {
    return `${diffMin}m ago`;
  }
  const diffHr = Math.floor(diffMin / 60);
  if (diffHr < 24) {
    return `${diffHr}h ago`;
  }
  const diffDay = Math.floor(diffHr / 24);
  if (diffDay < 30) {
    return `${diffDay}d ago`;
  }
  const diffMonth = Math.floor(diffDay / 30);
  if (diffMonth < 12) {
    return `${diffMonth}mo ago`;
  }
  const diffYear = Math.floor(diffDay / 365);
  return `${diffYear}y ago`;
}

export function parseNonNegativeInt(raw: string): number | null {
  const trimmed = raw.trim();
  if (!/^\d+$/.test(trimmed)) {
    return null;
  }
  const parsed = Number(trimmed);
  if (!Number.isSafeInteger(parsed) || parsed < 0) {
    return null;
  }
  return parsed;
}

export function parsePositiveInt(raw: string): number | null {
  const parsed = parseNonNegativeInt(raw);
  if (parsed === null || parsed <= 0) {
    return null;
  }
  return parsed;
}
