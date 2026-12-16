import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";

test("collector preserves playback and sends only the requested sample", () => {
    let Processor, sent;
    class Base {
        constructor() { this.port = { postMessage: value => { sent = value; } }; }
    }
    const source = readFileSync(new URL("../public/pcm-worklet.js", import.meta.url), "utf8");
    runInNewContext(source, { AudioWorkletProcessor: Base, Float32Array, sampleRate: 4, registerProcessor: (_, p) => { Processor = p; } });
    const collector = new Processor();
    const left = Float32Array.of(0.5, 0.25, 0.1, 0.3);
    const right = Float32Array.of(0.1, 0.25, 0.3, 0.1);
    const output = [new Float32Array(4), new Float32Array(4)];
    collector.port.onmessage({ data: { type: "arm", id: "track" } });
    for (let i = 0; i < 3; i++) collector.process([[left, right]], [output]);
    assert.deepEqual(output[0], left);
    assert.deepEqual(output[1], right);
    assert.equal(sent.id, "track");
    assert.equal(sent.samples.length, 12);
    assert.ok(Math.abs(sent.samples[0] - 0.3) < 0.0001);
    collector.port.onmessage({ data: { type: "cancel" } });
    assert.equal(collector.samples, null);
});
