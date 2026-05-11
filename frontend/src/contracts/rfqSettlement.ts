// Vendored ABI subset for RfqSettlement.sol — settleRfqQuote, verifyQuote, RfqFilled.
// Source of truth: clob/contracts/src/v2/RfqSettlement.sol
// Pinned commit: 3a355ff8c5d546ed565efda89ae50c1703da5da4
// Regenerate from repo root: `make verify-abi` (and bump CLOB_COMMIT in Makefile)
//
// Do NOT edit by hand. Run `make abi-frontend` to refresh from the vendored JSON.

export const rfqSettlementAbi = [
  {
    type: "function",
    name: "settleRfqQuote",
    stateMutability: "nonpayable",
    inputs: [
      {
        name: "quote",
        type: "tuple",
        components: [
          { name: "quoteId", type: "bytes32" },
          { name: "taker", type: "address" },
          { name: "recipient", type: "address" },
          { name: "sellToken", type: "address" },
          { name: "buyToken", type: "address" },
          { name: "sellAmount", type: "uint256" },
          { name: "buyAmount", type: "uint256" },
          { name: "feeAmount", type: "uint256" },
          { name: "expiry", type: "uint64" },
        ],
      },
      {
        name: "slices",
        type: "tuple[]",
        components: [
          { name: "reservationId", type: "bytes32" },
          { name: "orderId", type: "bytes32" },
          { name: "maker", type: "address" },
          { name: "proceedsReceiver", type: "address" },
          { name: "inputAmount", type: "uint256" },
          { name: "outputAmount", type: "uint256" },
        ],
      },
      { name: "operatorSig", type: "bytes" },
    ],
    outputs: [],
  },
  {
    type: "function",
    name: "verifyQuote",
    stateMutability: "view",
    inputs: [
      {
        name: "quote",
        type: "tuple",
        components: [
          { name: "quoteId", type: "bytes32" },
          { name: "taker", type: "address" },
          { name: "recipient", type: "address" },
          { name: "sellToken", type: "address" },
          { name: "buyToken", type: "address" },
          { name: "sellAmount", type: "uint256" },
          { name: "buyAmount", type: "uint256" },
          { name: "feeAmount", type: "uint256" },
          { name: "expiry", type: "uint64" },
        ],
      },
      {
        name: "slices",
        type: "tuple[]",
        components: [
          { name: "reservationId", type: "bytes32" },
          { name: "orderId", type: "bytes32" },
          { name: "maker", type: "address" },
          { name: "proceedsReceiver", type: "address" },
          { name: "inputAmount", type: "uint256" },
          { name: "outputAmount", type: "uint256" },
        ],
      },
      { name: "operatorSig", type: "bytes" },
    ],
    outputs: [{ name: "", type: "bool" }],
  },
  {
    type: "event",
    name: "RfqFilled",
    anonymous: false,
    inputs: [
      { name: "quoteId", type: "bytes32", indexed: true },
      { name: "taker", type: "address", indexed: true },
      { name: "recipient", type: "address", indexed: true },
      { name: "sellToken", type: "address", indexed: false },
      { name: "buyToken", type: "address", indexed: false },
      { name: "sellAmount", type: "uint256", indexed: false },
      { name: "buyAmount", type: "uint256", indexed: false },
      { name: "feeAmount", type: "uint256", indexed: false },
      { name: "sliceCount", type: "uint256", indexed: false },
    ],
  },
] as const;

export type RfqQuoteStruct = {
  quoteId: `0x${string}`;
  taker: `0x${string}`;
  recipient: `0x${string}`;
  sellToken: `0x${string}`;
  buyToken: `0x${string}`;
  sellAmount: bigint;
  buyAmount: bigint;
  feeAmount: bigint;
  expiry: bigint;
};

export type QuoteSliceStruct = {
  reservationId: `0x${string}`;
  orderId: `0x${string}`;
  maker: `0x${string}`;
  proceedsReceiver: `0x${string}`;
  inputAmount: bigint;
  outputAmount: bigint;
};
