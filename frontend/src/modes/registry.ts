import type { ComponentType } from 'react';
import type { ModeProps } from './types';

export interface ModeDefinition {
  /** URL hash and DOM id fragment, for example `scientific`. */
  id: string;
  /** Tab label. */
  label: string;
  /** Lazy import: each mode is its own chunk, loaded on first visit. */
  load: () => Promise<{ default: ComponentType<ModeProps> }>;
}

/**
 * The ordered list of modes. The tab bar is generated from it, so only
 * implemented modes appear. The order is the tab order: Simple, Scientific,
 * Currency.
 *
 * Registration points (one line each, so parallel work merges cleanly):
 *   - Simple mode adds its entry on the line marked [M2], before Scientific.
 *   - Currency mode adds its entry on the line marked [M3], after Scientific.
 */
export const modes: readonly ModeDefinition[] = [
  // [M2] { id: 'simple', label: 'Simple', load: () => import('./simple/SimpleMode') },
  { id: 'scientific', label: 'Scientific', load: () => import('./scientific/ScientificMode') },
  // [M3] { id: 'currency', label: 'Currency', load: () => import('./currency/CurrencyMode') },
];
