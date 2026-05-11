"use client";

import { useEffect, useState } from "react";

// Countdown shows the remaining seconds until `unixSeconds`. When it hits
// zero it calls onExpire() so the parent can flip the panel out of
// "quote-shown".
export function Countdown({
  unixSeconds,
  onExpire,
}: {
  unixSeconds: number;
  onExpire?: () => void;
}) {
  const [remaining, setRemaining] = useState(
    () => unixSeconds - Math.floor(Date.now() / 1000),
  );

  useEffect(() => {
    if (remaining <= 0) {
      onExpire?.();
      return;
    }
    const t = setInterval(() => {
      const next = unixSeconds - Math.floor(Date.now() / 1000);
      setRemaining(next);
      if (next <= 0) onExpire?.();
    }, 500);
    return () => clearInterval(t);
  }, [unixSeconds, remaining, onExpire]);

  if (remaining <= 0) return <span className="error">expired</span>;
  return <span className="muted">{remaining}s</span>;
}
