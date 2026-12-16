export const FADE_SECONDS = 1.5;

export function playbackGain(position: number, duration: number): number {
    const start = Math.max(0, Math.min(1, position / FADE_SECONDS));
    const end = Number.isFinite(duration) && duration > 0
        ? Math.max(0, Math.min(1, (duration - position) / FADE_SECONDS)) : 1;
    return Math.min(start, end);
}
