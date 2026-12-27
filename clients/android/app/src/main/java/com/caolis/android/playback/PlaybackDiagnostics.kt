package com.caolis.android.playback

/** Tracks rebuffering without retaining media identifiers or network addresses. */
internal object PlaybackDiagnostics {
    data class Snapshot(val underruns: Long, val bufferedMs: Long, val longestRebufferMs: Long)
    private var ready = false
    private var rebufferStarted = -1L
    private var underruns = 0L
    private var buffered = 0L
    private var longest = 0L

    @Synchronized fun newItem(now: Long) {
        finishRebuffer(now)
        ready = false
        buffered = 0
    }

    @Synchronized fun state(isReady: Boolean, isBuffering: Boolean, wantsPlayback: Boolean, now: Long) {
        if (isReady) ready = true
        if (isBuffering && ready && wantsPlayback) {
            if (rebufferStarted < 0) { rebufferStarted = now; underruns++ }
        } else finishRebuffer(now)
    }

    private fun finishRebuffer(now: Long) {
        if (rebufferStarted >= 0) {
            longest = maxOf(longest, now - rebufferStarted)
            rebufferStarted = -1
        }
    }

    @Synchronized fun updateBuffer(ms: Long) { buffered = ms.coerceAtLeast(0) }
    @Synchronized fun snapshot(now: Long) = Snapshot(underruns, buffered,
        maxOf(longest, if (rebufferStarted >= 0) now - rebufferStarted else 0))
}
