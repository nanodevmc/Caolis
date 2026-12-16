export function trackMediaUrl(id: string, online: boolean): string {
    return (online ? "/online-media/" : "/media/") + encodeURIComponent(id);
}

// Call play synchronously from the click handler so WebView can use the
// current user activation. The returned promise reports playback failures.
export function playFromGesture(audio: HTMLAudioElement, id: string, online: boolean, reuse: boolean): Promise<void> {
    if (!reuse) {
        audio.src = trackMediaUrl(id, online);
        audio.load();
    } else if (audio.ended) {
        audio.currentTime = 0;
    }
    return audio.play();
}
