"use client";

import { useAccount, useConnect, useDisconnect } from "wagmi";
import { injected } from "wagmi/connectors";

function short(addr: string) {
  return `${addr.slice(0, 6)}…${addr.slice(-4)}`;
}

export function ConnectButton() {
  const { address, isConnected } = useAccount();
  const { connect, isPending } = useConnect();
  const { disconnect } = useDisconnect();

  if (isConnected && address) {
    return (
      <div className="row" style={{ justifyContent: "space-between" }}>
        <span className="muted">{short(address)}</span>
        <button onClick={() => disconnect()}>Disconnect</button>
      </div>
    );
  }
  return (
    <button onClick={() => connect({ connector: injected() })} disabled={isPending}>
      {isPending ? "Connecting…" : "Connect wallet"}
    </button>
  );
}
