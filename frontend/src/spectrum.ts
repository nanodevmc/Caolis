// Logarithmic frequency bands cover the entire display, including the edges.
export function updateSpectrum(bins: Uint8Array, levels: Float32Array, peak: number): number {
    let maximum = 0;
    for (let i = 1; i < Math.min(512, bins.length); i++) maximum = Math.max(maximum, bins[i]);
    const nextPeak = Math.max(48, maximum, peak * 0.985);
    for (let i = 0; i < levels.length; i++) {
        const start = Math.min(bins.length - 1, Math.max(1, Math.floor(Math.pow(512, i / levels.length))));
        const end = Math.min(bins.length, Math.max(start + 1, Math.floor(Math.pow(512, (i + 1) / levels.length))));
        let energy = 0;
        for (let j = start; j < end; j++) energy = Math.max(energy, bins[j]);
        const target = Math.sqrt(energy / nextPeak);
        levels[i] += (target - levels[i]) * (target > levels[i] ? 0.65 : 0.3);
    }
    return nextPeak;
}
