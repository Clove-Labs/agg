"use client";

// Friendly mapping from backend error codes / chain reverts to user-facing
// messages. Codes the issue specifically calls out get bespoke copy; the
// fall-through preserves the raw code so a future bug is at least
// debuggable.
const COPY: Record<string, string> = {
  NO_QUOTE: "No source could quote this trade. Try a different size.",
  NO_SOURCE: "This market isn't supported by any configured source.",
  QUOTE_EXPIRED: "The quote expired before you signed. Hit refresh.",
  TX_REVERTED: "The on-chain transaction reverted.",
  USER_REJECTED: "You rejected the signature in your wallet.",
  UNKNOWN_QUOTE: "The backend forgot this quote (TTL elapsed). Refresh.",
  UNAUTHORIZED: "The configured source rejected our API key.",
};

export function ErrorBanner({
  code,
  message,
  details,
}: {
  code: string;
  message?: string;
  details?: Record<string, string>;
}) {
  const human = COPY[code] ?? message ?? code;
  return (
    <div className="panel" style={{ borderColor: "var(--error)" }}>
      <div className="error" style={{ fontWeight: 600 }}>
        {code}
      </div>
      <div>{human}</div>
      {details && Object.keys(details).length > 0 && (
        <ul style={{ marginTop: 8, paddingLeft: 18 }} className="muted">
          {Object.entries(details).map(([src, reason]) => (
            <li key={src}>
              <code>{src}</code>: {reason}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
