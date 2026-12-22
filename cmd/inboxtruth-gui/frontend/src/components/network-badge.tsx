import { LoaderCircle, TriangleAlert, Wifi, Zap } from "lucide-react";
import { Hint } from "@/components/hint";
import type { Info, Network } from "@/lib/backend";
import { useStore } from "@/lib/store";

function lookOf(network: Network | null, isQuickOnly: boolean, terms: Info["terms"]) {
  if (isQuickOnly) {
    return { icon: Zap, className: "", label: "Quick check", text: `Turned on in Settings. ${terms.quickCheck}` };
  }
  if (!network) {
    return { icon: LoaderCircle, className: "animate-spin", label: "Checking your network", text: "Finding out whether this network lets the app reach mail servers." };
  }
  if (network.canReachMailServers) {
    return { icon: Wifi, className: "text-valid", label: "Full check ready", text: terms.fullCheck };
  }
  if (network.problem) {
    return { icon: TriangleAlert, className: "text-risky", label: "Server not connected", text: network.problem };
  }
  return { icon: Zap, className: "text-risky", label: "Quick check", text: `Mail servers cannot be reached. ${terms.quickCheck}` };
}

/** Tells which kind of check will run, and why. */
export function NetworkBadge() {
  const { info, network, settings } = useStore();
  const { icon: Icon, className, label, text } = lookOf(network, settings.quickOnly, info.terms);
  return (
    <Hint text={text}>
      <span tabIndex={0} className="inline-flex h-7 items-center gap-1.5 rounded-lg border px-2.5 text-xs text-muted-foreground outline-none focus-visible:ring-3 focus-visible:ring-ring/50">
        <Icon className={`size-3.5 ${className}`} aria-hidden />
        {label}
      </span>
    </Hint>
  );
}
