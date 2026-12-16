import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import ts from "typescript";

const source = readFileSync(new URL("../src/audio-output.ts", import.meta.url), "utf8");
const js = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ESNext } }).outputText;
const { automaticOutput, isHeadset } = await import("data:text/javascript;base64," + Buffer.from(js).toString("base64"));
const speaker = { deviceId: "speaker", label: "Speakers" };
const first = { deviceId: "one", label: "Наушники" };
const second = { deviceId: "two", label: "AirPods Pro" };

test("new headphones take priority and remain selected until disconnected", () => {
    assert.equal(automaticOutput([speaker, first, second], new Set(["speaker", "one"]), "one"), "two");
    assert.equal(automaticOutput([speaker, first, second], new Set(["speaker", "one", "two"]), "two"), "two");
    assert.equal(automaticOutput([speaker], new Set(["speaker", "two"]), "two"), "");
    assert.equal(isHeadset("Bluetooth speakers"), false);
});
