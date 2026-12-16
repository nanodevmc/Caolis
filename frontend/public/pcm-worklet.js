// Pass audio through unchanged and collect one short mono sample on request.
class CaolisPcmCollector extends AudioWorkletProcessor {
    constructor() {
        super();
        this.samples = null;
        this.position = 0;
        this.id = "";
        this.port.onmessage = ({ data }) => {
            if (data.type === "arm") {
                this.id = data.id;
                this.samples = new Float32Array(Math.round(sampleRate * 3));
                this.position = 0;
            } else if (data.type === "cancel") {
                this.samples = null;
            }
        };
    }

    process(inputs, outputs) {
        const input = inputs[0] || [];
        const output = outputs[0] || [];
        for (let channel = 0; channel < output.length; channel++) {
            if (input.length) output[channel].set(input[Math.min(channel, input.length - 1)]);
        }
        if (this.samples && input.length && input[0].length) {
            for (let i = 0; i < input[0].length && this.position < this.samples.length; i++) {
                let value = 0;
                for (const channel of input) value += channel[i] || 0;
                this.samples[this.position++] = value / input.length;
            }
            if (this.position === this.samples.length) {
                const samples = this.samples;
                this.samples = null;
                this.port.postMessage({ id: this.id, samples, sampleRate }, [samples.buffer]);
            }
        }
        return true;
    }
}
registerProcessor("caolis-pcm-collector", CaolisPcmCollector);
