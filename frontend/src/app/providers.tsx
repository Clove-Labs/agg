"use client";

import { ReactNode, useState } from "react";
import { http, createConfig, WagmiProvider } from "wagmi";
import { injected } from "wagmi/connectors";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { sonic, anvil } from "@/lib/chains";

// Single wagmi config shared by the whole app. Both Sonic mainnet and the
// local anvil are listed; `activeChain` (via NEXT_PUBLIC_CHAIN_ID) just
// picks which the UI defaults to. The injected connector covers
// MetaMask / Rabby / Brave / Frame — every browser-injected wallet. No
// WalletConnect in v1.
export const wagmiConfig = createConfig({
  chains: [sonic, anvil],
  connectors: [injected()],
  transports: {
    [sonic.id]: http(),
    [anvil.id]: http(),
  },
});

export function Providers({ children }: { children: ReactNode }) {
  // Lazy-init the QueryClient so each browser tab gets its own and
  // hot-reload doesn't leak handlers.
  const [queryClient] = useState(() => new QueryClient());
  return (
    <WagmiProvider config={wagmiConfig}>
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    </WagmiProvider>
  );
}
