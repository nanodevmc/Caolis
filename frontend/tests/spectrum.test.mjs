import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import ts from "typescript";

const source = readFileSync(new URL("../src/spectrum.ts", import.meta.url), "utf8");
const js = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ESNext } }).outputText;
const { updateSpectrum } = await import("data:text/javascript;base64," + Buffer.from(js).toString("base64"));

test("spectrum responds across the display and decays in silence", () => {
    const bins = new Uint8Array(1024);
    const levels = new Float32Array(64);
    bins[1] = 220;
    bins[400] = 220;
    let peak = updateSpectrum(bins, levels, 48);
    assert.ok(levels[0] > 0);
    assert.ok(levels[61] > 0);
    const before = levels[0];
    bins.fill(0);
    peak = updateSpectrum(bins, levels, peak);
    assert.ok(levels[0] < before);
    assert.ok(peak >= 48);
});
