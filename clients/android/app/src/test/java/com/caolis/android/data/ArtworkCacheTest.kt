package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ArtworkCacheTest {
    @Test fun entriesExpireAndMissesRetryEarlier() {
        var time = 0L
        val cache = ArtworkCache(now = { time })
        val found = ArtworkKey("Song", "Artist", "Album")
        val missing = ArtworkKey("Other", "Artist", "")
        cache.put(found, "https://example.com/cover.jpg")
        cache.put(missing, null)
        time = 300_000L
        assertNull(cache.get(missing))
        assertEquals("https://example.com/cover.jpg", cache.get(found)?.url)
        time = 86_400_000L
        assertNull(cache.get(found))
    }

    @Test fun evictsLeastRecentlyUsedEntry() {
        val cache = ArtworkCache(capacity = 2, now = { 0L })
        val first = ArtworkKey("First", "Artist", "")
        val second = ArtworkKey("Second", "Artist", "")
        val third = ArtworkKey("Third", "Artist", "")
        cache.put(first, "first")
        cache.put(second, "second")
        cache.get(first)
        cache.put(third, "third")
        assertNull(cache.get(second))
        assertEquals("first", cache.get(first)?.url)
        assertEquals("third", cache.get(third)?.url)
    }
}
