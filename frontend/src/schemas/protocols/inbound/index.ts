import { z } from 'zod';

import { HysteriaInboundSettingsSchema } from './hysteria';
import { MasqueInboundSettingsSchema } from './masque';
import { MixedInboundSettingsSchema } from './mixed';
import { TuicInboundSettingsSchema } from './tuic';
import { TunnelInboundSettingsSchema } from './tunnel';
import { VlessInboundSettingsSchema } from './vless';
import { WireguardInboundSettingsSchema } from './wireguard';

export * from './hysteria';
export * from './masque';
export * from './mixed';
export * from './tuic';
export * from './tunnel';
export * from './vless';
export * from './wireguard';

// Tagged-wrapper discriminated union. The discriminator (`protocol`) lives on
// the wrapper, not inside `settings`, mirroring the wire format Xray emits:
//   { protocol: 'vless', settings: { clients: [...], ... }, ... }
// Consumers narrow on `.protocol` and TypeScript narrows `.settings` to the
// matching leaf type.
export const InboundSettingsSchema = z.discriminatedUnion('protocol', [
  z.object({ protocol: z.literal('vless'), settings: VlessInboundSettingsSchema }),
  z.object({ protocol: z.literal('wireguard'), settings: WireguardInboundSettingsSchema }),
  z.object({ protocol: z.literal('hysteria'), settings: HysteriaInboundSettingsSchema }),
  z.object({ protocol: z.literal('mixed'), settings: MixedInboundSettingsSchema }),
  z.object({ protocol: z.literal('tunnel'), settings: TunnelInboundSettingsSchema }),
  z.object({ protocol: z.literal('tuic'), settings: TuicInboundSettingsSchema }),
  z.object({ protocol: z.literal('masque'), settings: MasqueInboundSettingsSchema }),
]);
export type InboundSettings = z.infer<typeof InboundSettingsSchema>;
