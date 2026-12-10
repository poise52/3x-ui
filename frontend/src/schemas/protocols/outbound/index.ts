import { z } from 'zod';

import { BlackholeOutboundSettingsSchema } from './blackhole';
import { DNSOutboundSettingsSchema } from './dns';
import { FreedomOutboundSettingsSchema } from './freedom';
import { HttpOutboundSettingsSchema } from './http';
import { HysteriaOutboundSettingsSchema } from './hysteria';
import { MasqueOutboundSettingsSchema } from './masque';
import { LoopbackOutboundSettingsSchema } from './loopback';
import { SocksOutboundSettingsSchema } from './socks';
import { VlessOutboundSettingsSchema } from './vless';
import { WireguardOutboundSettingsSchema } from './wireguard';

export * from './blackhole';
export * from './dns';
export * from './freedom';
export * from './http';
export * from './hysteria';
export * from './masque';
export * from './loopback';
export * from './socks';
export * from './vless';
export * from './wireguard';

export const OutboundSettingsSchema = z.discriminatedUnion('protocol', [
  z.object({ protocol: z.literal('vless'), settings: VlessOutboundSettingsSchema }),
  z.object({ protocol: z.literal('wireguard'), settings: WireguardOutboundSettingsSchema }),
  z.object({ protocol: z.literal('hysteria'), settings: HysteriaOutboundSettingsSchema }),
  z.object({ protocol: z.literal('masque'), settings: MasqueOutboundSettingsSchema }),
  z.object({ protocol: z.literal('http'), settings: HttpOutboundSettingsSchema }),
  z.object({ protocol: z.literal('socks'), settings: SocksOutboundSettingsSchema }),
  z.object({ protocol: z.literal('freedom'), settings: FreedomOutboundSettingsSchema }),
  z.object({ protocol: z.literal('blackhole'), settings: BlackholeOutboundSettingsSchema }),
  z.object({ protocol: z.literal('dns'), settings: DNSOutboundSettingsSchema }),
  z.object({ protocol: z.literal('loopback'), settings: LoopbackOutboundSettingsSchema }),
]);
export type OutboundSettings = z.infer<typeof OutboundSettingsSchema>;
