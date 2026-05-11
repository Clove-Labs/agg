import { defineChain } from "viem";

// Sonic mainnet — agg's only target chain in v1.
// chainId, native symbol, explorer all mirror the chain spec at
// https://docs.soniclabs.com/.
export const sonic = defineChain({
  id: 146,
  name: "Sonic",
  nativeCurrency: { name: "Sonic", symbol: "S", decimals: 18 },
  rpcUrls: {
    default: {
      http: [
        process.env.NEXT_PUBLIC_SONIC_RPC ?? "https://rpc.soniclabs.com",
      ],
    },
  },
  blockExplorers: {
    default: { name: "SonicScan", url: "https://sonicscan.org" },
  },
});

// Local anvil for end-to-end-against-CLOB testing. Selected when
// NEXT_PUBLIC_CHAIN_ID=31337 is set in the env.
export const anvil = defineChain({
  id: 31337,
  name: "Anvil (local)",
  nativeCurrency: { name: "Ether", symbol: "ETH", decimals: 18 },
  rpcUrls: {
    default: {
      http: [process.env.NEXT_PUBLIC_SONIC_RPC ?? "http://localhost:8545"],
    },
  },
  blockExplorers: {
    default: { name: "Local", url: "http://localhost:8545" },
  },
});

// activeChain is whichever the env points us at; defaults to Sonic mainnet
// so a missing var doesn't accidentally connect to a forked fork.
const envChainID = process.env.NEXT_PUBLIC_CHAIN_ID;
export const activeChain = envChainID === "31337" ? anvil : sonic;
