import { activeChain } from "./chains";

// Pulled from agg/config/contracts.json. The frontend hand-codes the chain
// map because Next.js can't `import` JSON at the type level without extra
// config (and a hand-typed map is one source of bugs less).
const ADDRESS_BY_CHAIN: Record<number, { rfqSettlement: `0x${string}` }> = {
  146: {
    // Sonic mainnet — placeholder until the CLOB ships.
    rfqSettlement: "0x0000000000000000000000000000000000000000",
  },
  31337: {
    // Local anvil — matches clob/contracts/deployments/local.json.
    rfqSettlement: "0x3b28443D5944438c3add39Ccd2B6E4ed80891E0f",
  },
};

export const rfqSettlementAddress: `0x${string}` =
  ADDRESS_BY_CHAIN[activeChain.id]?.rfqSettlement ??
  "0x0000000000000000000000000000000000000000";

if (rfqSettlementAddress === "0x0000000000000000000000000000000000000000") {
  // eslint-disable-next-line no-console
  console.warn(
    `RfqSettlement address is unset for chain ${activeChain.id}. ` +
      "Settlement calls will revert until config/contracts.json is populated.",
  );
}
