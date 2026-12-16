import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import ts from "typescript";

const source = readFileSync(new URL("../src/playback-source.ts", import.meta.url), "utf8");
const js = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ESNext } }).outputText;
const { trackMediaUrl, playFromGesture } = await import("data:text/javascript;base64," + Buffer.from(js).toString("base64"));

test("one gesture loads and starts playback before any asynchronous continuation", async () => {
    const calls = [];
    const audio = { set src(value) { calls.push(value); }, load() { calls.push("load"); },
        play() { calls.push("play"); return Promise.resolve(); } };
    const playing = playFromGesture(audio, "zaycev-1", true, false);
    assert.deepEqual(calls, ["/online-media/zaycev-1", "load", "play"]);
    await playing;
});

test("resuming an ended track resets its position without reloading", async () => {
    const audio = { ended: true, currentTime: 90, play() { return Promise.resolve(); }, load() { throw Error("unexpected reload"); } };
    await playFromGesture(audio, "local", false, true);
    assert.equal(audio.currentTime, 0);
    assert.equal(trackMediaUrl("a/b", false), "/media/a%2Fb");
});
