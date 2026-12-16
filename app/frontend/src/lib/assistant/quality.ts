import type { AssistSettings } from '../api';

/** The three ready qualities of the Assistant: performance, standard, quality. Choosing one sets these and leaves the rest. */
export const PRESETS: Record<'eco' | 'normal' | 'hq', Pick<AssistSettings, 'colors' | 'fps' | 'mbit' | 'nolimit'>> = {
  eco: { colors: '256', fps: 8, mbit: 1, nolimit: false },
  normal: { colors: '24', fps: 15, mbit: 4, nolimit: false },
  hq: { colors: '24', fps: 30, mbit: 12, nolimit: false },
};
export const PRESET_IDS = ['eco', 'normal', 'hq'] as const;
export const PRESET_ICONS = { eco: 'leaf', normal: 'gauge', hq: 'sparkles' } as const;
export const COLORS = ['24', '16', '256', 'gray'] as const;
/** The values of the fine settings; "no limit" of the traffic is one more beside the last. */
export const FPS_STEPS = [5, 8, 15, 20, 30] as const;
export const MBIT_STEPS = [0.5, 1, 2, 4, 8, 12] as const;

/** The preset the settings equal, or 'custom'. The pointer and "lower by itself" are not part of one; VP9 has no colour modes. */
export function presetOf(s: AssistSettings): 'eco' | 'normal' | 'hq' | 'custom' {
  return (
    PRESET_IDS.find((id) => {
      const p = PRESETS[id];
      return p.fps === s.fps && p.nolimit === s.nolimit && (s.nolimit || p.mbit === s.mbit) && (s.codec === 'vp9' || p.colors === s.colors);
    }) ?? 'custom'
  );
}
