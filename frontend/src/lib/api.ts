// Backend HTTP client. The agg backend (#11 / #13) exposes:
//   POST /quote
//   GET  /quote/:id
//   POST /quote/:id/submitted

const BACKEND_URL =
  process.env.NEXT_PUBLIC_BACKEND_URL ?? "http://localhost:8080";

export interface QuoteRequest {
  marketId: string;
  side: "buy" | "sell";
  quantity: string;
  takerWallet: `0x${string}`;
  recipient: `0x${string}`;
}

export interface QuoteEnvelope {
  quote: {
    quoteId: `0x${string}`;
    taker: `0x${string}`;
    recipient: `0x${string}`;
    sellToken: `0x${string}`;
    buyToken: `0x${string}`;
    sellAmount: string;
    buyAmount: string;
    feeAmount: string;
    expiry: string;
  };
  slices: Array<{
    reservationId: `0x${string}`;
    orderId: `0x${string}`;
    maker: `0x${string}`;
    proceedsReceiver: `0x${string}`;
    inputAmount: string;
    outputAmount: string;
  }>;
  signature: `0x${string}`;
  eip712Domain: {
    name: string;
    version: string;
    chainId: number;
    verifyingContract: `0x${string}`;
  };
}

export interface QuoteResponse {
  id: string;
  source: string;
  envelope: QuoteEnvelope;
}

export interface QuoteStatusResponse extends QuoteResponse {
  status: "issued" | "submitted" | "consumed" | "expired";
  txHash: `0x${string}` | null;
}

export interface BackendError {
  error: {
    code: string;
    message?: string;
    details?: Record<string, string>;
  };
}

// requestQuote calls POST /quote. Throws a BackendError-shaped object on 4xx/5xx.
export async function requestQuote(req: QuoteRequest): Promise<QuoteResponse> {
  const res = await fetch(`${BACKEND_URL}/quote`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(req),
  });
  if (!res.ok) throw await toBackendError(res);
  return res.json();
}

export async function getQuote(id: string): Promise<QuoteStatusResponse> {
  const res = await fetch(`${BACKEND_URL}/quote/${id}`);
  if (!res.ok) throw await toBackendError(res);
  return res.json();
}

export async function notifySubmitted(
  id: string,
  txHash: `0x${string}`,
): Promise<void> {
  const res = await fetch(`${BACKEND_URL}/quote/${id}/submitted`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ txHash }),
  });
  if (!res.ok) throw await toBackendError(res);
}

async function toBackendError(res: Response): Promise<BackendError> {
  try {
    return (await res.json()) as BackendError;
  } catch {
    return {
      error: { code: `HTTP_${res.status}`, message: res.statusText },
    };
  }
}
