import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import ts from "typescript";

const source = readFileSync(new URL("../src/discovery.ts", import.meta.url), "utf8");
const js = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.ESNext, target: ts.ScriptTarget.ES2022 } }).outputText;
const { normalizeSearch, artistNames, matchesSearch, mergeResults, httpsUrl } =
    await import("data:text/javascript;base64," + Buffer.from(js).toString("base64"));
const track = (id, title, artist, extra = {}) => ({ id, title, artist, album: "", durationSeconds: 100, ...extra });

test("search handles Russian spelling, accents and multiple words", () => {
    assert.equal(normalizeSearch("Ёж, Beyoncé"), "еж beyonce");
    assert.ok(matchesSearch(track("1", "Династия", "VILLIAN × madk1d"), "madk1d династия"));
    assert.deepEqual(artistNames(track("1", "Song", "One × Two")), ["One", "Two"]);
});

test("merge prefers local matches and excludes previews and duplicate titles", () => {
    const local = [track("local", "Song", "Artist")];
    const remote = [track("remote", "Song", "Artist", { streamUrl: "https://example.com/audio" }),
        track("short", "Short", "Artist", { durationSeconds: 30 }), track("preview", "Preview", "Artist", { preview: true })];
    assert.deepEqual(mergeResults(local, remote, "Artist").map(x => x.id), ["local"]);
});

test("external links require HTTPS without credentials", () => {
    assert.equal(httpsUrl("javascript:alert(1)"), "");
    assert.equal(httpsUrl("https://user:pass@example.com/"), "");
    assert.equal(httpsUrl("https://example.com"), "https://example.com/");
});
