// Hardcoded market catalogue for v1. The acceptance criteria for #14 calls
// for this — a /markets backend endpoint can be added later if the source
// set churns. Each entry maps to a `marketId` the configured RFQ sources
// advertise via `SupportedMarkets()`; mismatches will surface as `NO_SOURCE`
// at the backend.
export interface Market {
  id: string;
  baseSymbol: string;
  baseAddress: `0x${string}`;
  baseDecimals: number;
  quoteSymbol: string;
  quoteAddress: `0x${string}`;
  quoteDecimals: number;
}

// Seed the dropdown with the canonical mock-maker market so a fresh checkout
// surfaces something useful in dev. Production deployments should override
// via build-time constants once Sonic mainnet token addresses land.
export const MARKETS: Market[] = [
  {
    id: "MOCK-USDC",
    baseSymbol: "MOCK",
    baseAddress: "0x1111111111111111111111111111111111111111",
    baseDecimals: 18,
    quoteSymbol: "USDC",
    quoteAddress: "0x2222222222222222222222222222222222222222",
    quoteDecimals: 6,
  },
];

export const findMarket = (id: string): Market | undefined =>
  MARKETS.find((m) => m.id === id);
