import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import ts from "typescript";

const source = readFileSync(new URL("../src/audio-envelope.ts", import.meta.url), "utf8");
const javascript = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ESNext } }).outputText;
const { playbackGain } = await import(`data:text/javascript;base64,${Buffer.from(javascript).toString("base64")}`);

test("gain rises at the start and falls at the end", () => {
    assert.equal(playbackGain(0, 60), 0);
    assert.equal(playbackGain(0.75, 60), 0.5);
    assert.equal(playbackGain(15, 60), 1);
    assert.equal(playbackGain(59.25, 60), 0.5);
    assert.equal(playbackGain(60, 60), 0);
});

test("unknown duration still fades in", () => {
    assert.equal(playbackGain(0.75, NaN), 0.5);
    assert.equal(playbackGain(10, Infinity), 1);
});
