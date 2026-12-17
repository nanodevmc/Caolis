import { updateSpectrum } from "./spectrum";

// The analyser follows the audio element used for playback. Drawing is limited
// to animation frames while sound is playing.
export class AudioVisualizer {
    private context?: AudioContext;
    private analyser?: AnalyserNode;
    private frame = 0;
    private levels = new Float32Array(64);
    private bins?: Uint8Array<ArrayBuffer>;
    private peak = 48;
    private theme = "";
    private color = "";
    private collector?: AudioWorkletNode;
    private trackId = "";
    private analyzed = false;
    private submitted = new Set<string>();

    constructor(private readonly audio: HTMLAudioElement,
        private readonly onSamples: (id: string, samples: Float32Array, sampleRate: number) => Promise<void>) {
        audio.addEventListener("play", () => this.start());
        audio.addEventListener("pause", () => this.stop());
        audio.addEventListener("ended", () => this.stop());
    }

    async prepare() {
        try {
            if (!this.context) {
                const context = new AudioContext();
                const analyser = context.createAnalyser();
                analyser.fftSize = 2048;
                analyser.smoothingTimeConstant = 0.45;
                const source = context.createMediaElementSource(this.audio);
                source.connect(analyser);
                analyser.connect(context.destination);
                this.context = context;
                this.analyser = analyser;
                this.bins = new Uint8Array(analyser.frequencyBinCount);
                void this.attachCollector(context, analyser);
                const sink = context as AudioContext & { setSinkId?: (id: string) => Promise<void> };
                const preferred = localStorage.getItem("caolis:audio-output");
                if (localStorage.getItem("caolis:audio-output-mode") === "manual" && preferred && sink.setSinkId) await sink.setSinkId(preferred);
            }
            if (this.context.state === "suspended") await this.context.resume();
        } catch (error) {
            console.warn("Audio visualizer unavailable", error);
        }
    }

    setTrack(id: string, analyzed: boolean) {
        if (this.trackId === id && this.analyzed === analyzed) return;
        this.trackId = id;
        this.analyzed = analyzed;
        this.collector?.port.postMessage({ type: "cancel" });
        if (!this.audio.paused) this.arm();
    }

    private async attachCollector(context: AudioContext, analyser: AnalyserNode) {
        try {
            await context.audioWorklet.addModule("/pcm-worklet.js");
            const node = new AudioWorkletNode(context, "caolis-pcm-collector");
            node.port.onmessage = ({ data }: MessageEvent<{ id: string; samples: Float32Array; sampleRate: number }>) => {
                if (!data.id || !(data.samples instanceof Float32Array) || this.submitted.has(data.id)) return;
                this.submitted.add(data.id);
                void this.onSamples(data.id, data.samples, data.sampleRate).catch(() => this.submitted.delete(data.id));
            };
            analyser.disconnect(context.destination);
            try { analyser.connect(node); node.connect(context.destination); }
            catch (error) { analyser.disconnect(); analyser.connect(context.destination); throw error; }
            this.collector = node;
            if (!this.audio.paused) this.arm();
        } catch (error) {
            console.warn("Audio feature collection unavailable", error);
        }
    }

    private arm() {
        if (this.trackId && !this.analyzed && !this.submitted.has(this.trackId)) {
            this.collector?.port.postMessage({ type: "arm", id: this.trackId });
        }
    }

    async setSink(id: string): Promise<boolean> {
        const context = this.context as (AudioContext & { setSinkId?: (id: string) => Promise<void> }) | undefined;
        if (context?.setSinkId) { await context.setSinkId(id); return true; }
        return false;
    }

    get hasContext() { return !!this.context; }

    private start() {
        cancelAnimationFrame(this.frame);
        void this.prepare();
        this.arm();
        const draw = () => {
            if (this.audio.paused || this.audio.ended) { this.stop(); return; }
            if (this.analyser && this.bins) {
                this.analyser.getByteFrequencyData(this.bins);
                this.peak = updateSpectrum(this.bins, this.levels, this.peak);
                document.querySelectorAll<HTMLCanvasElement>("canvas[data-wave]").forEach(wave => this.draw(wave));
            }
            this.frame = requestAnimationFrame(draw);
        };
        this.frame = requestAnimationFrame(draw);
    }

    private draw(wave: HTMLCanvasElement) {
        const ctx = wave.getContext("2d");
        if (!ctx) return;
        const theme = document.documentElement.dataset.theme ?? "";
        if (!this.color || this.theme !== theme) {
            this.theme = theme;
            this.color = getComputedStyle(wave).color;
        }
        if (!wave.classList.contains("is-live")) wave.classList.add("is-live");
        ctx.clearRect(0, 0, wave.width, wave.height);
        ctx.fillStyle = this.color;
        const slot = wave.width / this.levels.length;
        for (let i = 0; i < this.levels.length; i++) {
            const height = Math.max(10, this.levels[i] * wave.height * 0.9);
            const width = slot * 0.53;
            ctx.beginPath();
            ctx.roundRect(i * slot + (slot - width) / 2, (wave.height - height) / 2, width, height, width / 2);
            ctx.fill();
        }
    }

    private stop() {
        cancelAnimationFrame(this.frame);
        this.frame = 0;
        this.levels.fill(0);
        this.collector?.port.postMessage({ type: "cancel" });
        this.peak = 48;
        document.querySelectorAll<HTMLCanvasElement>("canvas[data-wave]").forEach(wave => {
            wave.getContext("2d")?.clearRect(0, 0, wave.width, wave.height);
            wave.classList.remove("is-live");
        });
    }
}
