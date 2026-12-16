export type SearchTrack = {
    id: string;
    title: string;
    artist: string;
    artists?: string[] | null;
    album: string;
    streamUrl?: string;
    preview?: boolean;
    durationSeconds: number;
};

export function normalizeSearch(value: string): string {
    return value.toLocaleLowerCase().replace(/ё/g, "е").normalize("NFKD")
        .replace(/\p{M}+/gu, "").replace(/[^\p{L}\p{N}]+/gu, " ").trim();
}

export function artistNames(track: Pick<SearchTrack, "artist" | "artists">): string[] {
    const names = track.artists?.length ? track.artists : track.artist.split(/\s*;\s*|\s+[×&]\s+|\s+feat\.?\s+/iu);
    return [...new Set(names.map(name => name.trim()).filter(Boolean))];
}

export function matchesSearch(track: SearchTrack, query: string): boolean {
    const fields = normalizeSearch([track.title, track.artist, track.album, ...artistNames(track)].join(" "));
    return normalizeSearch(query).split(" ").filter(Boolean).every(term => fields.includes(term));
}

export function mergeResults<T extends SearchTrack>(local: T[], remote: T[], query: string): T[] {
    const q = normalizeSearch(query);
    const score = (track: SearchTrack) => {
        const title = normalizeSearch(track.title);
        const artist = normalizeSearch(track.artist);
        return (q && title === q ? 8 : q && title.startsWith(q) ? 5 : 0)
            + (q && artist === q ? 4 : 0) + (!track.streamUrl ? 3 : 1);
    };
    const seen = new Set<string>();
    return [...local.filter(track => matchesSearch(track, query)), ...remote]
        .filter(track => !track.preview && (track.durationSeconds <= 0 || track.durationSeconds >= 35))
        .sort((a, b) => score(b) - score(a))
        .filter(track => {
            const names = artistNames(track).map(normalizeSearch).sort().join("|");
            const key = normalizeSearch(track.title) + "|" + names;
            const identity = key === "|" ? track.id : key;
            if (seen.has(identity)) return false;
            seen.add(identity);
            return true;
        });
}

export function httpsUrl(value: string | undefined): string {
    try {
        const url = new URL(value ?? "");
        return url.protocol === "https:" && !url.username && !url.password ? url.href : "";
    } catch { return ""; }
}
