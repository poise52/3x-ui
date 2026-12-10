import { z } from 'zod';

export const ProtocolSchema = z.enum([
  'vless',
  'wireguard',
  'hysteria',
  'mixed',
  'tunnel',
  'tuic',
  'masque',
]);
export type Protocol = z.infer<typeof ProtocolSchema>;

// Const map matching the legacy models/inbound.ts `Protocols` export so
// call sites can swap the import without touching `Protocols.VLESS`-style
// references throughout the codebase. Frozen so downstream code can't
// mutate the dispatch table. TUN is kept here for parity even though the
// Go backend's validator no longer accepts it — existing panel deployments
// may still have TUN inbounds saved that we want to render.
export const Protocols = Object.freeze({
  VLESS: 'vless',
  WIREGUARD: 'wireguard',
  HYSTERIA: 'hysteria',
  MIXED: 'mixed',
  TUNNEL: 'tunnel',
  TUIC: 'tuic',
  MASQUE: 'masque',
});
