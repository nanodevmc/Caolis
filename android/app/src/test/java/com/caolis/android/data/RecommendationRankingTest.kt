package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Test
import java.nio.ByteBuffer
import java.nio.ByteOrder

class RecommendationRankingTest {
    @Test fun waveKeepsGuestArtistsAcrossSoloTracks() {
        val duet = Track(id = "a", title = "Together", artist = "Madk1d, Cupsize", mediaUri = "")
        val solo = Track(id = "b", title = "Solo", artist = "Madk1d", mediaUri = "")
        val credits = RecommendationEngine.advanceWaveArtists(emptyList(), duet)
        assertEquals(listOf("Madk1d", "Cupsize"), RecommendationEngine.advanceWaveArtists(credits, solo))
        assertEquals(listOf("Madk1d", "Cupsize"), RecommendationEngine.discoverySeeds(listOf(solo), emptyMap(), duet))
    }

    @Test fun discoveryIncludesGuestArtists() {
        val tracks = listOf(Track(id = "a", title = "Together", artist = "Madk1d, Cupsize", mediaUri = ""))
        assertEquals(listOf("madk1d", "Cupsize"), RecommendationEngine.discoverySeeds(tracks, mapOf("madk1d" to 5)))
    }

    @Test fun discoveryKeepsCurrentCreditsAndIncludesLikedArtists() {
        val current = Track(id = "a", title = "Together", artist = "Madk1d, Cupsize", mediaUri = "")
        val seeds = RecommendationEngine.discoverySeeds(
            emptyList(), mapOf("History" to 10), current,
            mapOf("liked" to 1, "disliked" to -1),
        )
        assertEquals(listOf("Madk1d", "Cupsize", "History", "liked"), seeds)
    }

    @Test fun resolvesLikedPreferencesWithoutIncludingUnlikedOrBlankValues() {
        val tracks = listOf(
            Track(id = "a", title = "A", artist = " Artist ", genre = " Rap ", mediaUri = ""),
            Track(id = "b", title = "B", artist = "Other", genre = "Rock", mediaUri = ""),
            Track(id = "c", title = "C", artist = " ", genre = "RAP", mediaUri = ""),
        )
        val (artists, genres) = RecommendationEngine.likedPreferences(tracks, setOf("a", "c", "missing"))
        assertEquals(setOf("artist"), artists)
        assertEquals(setOf("rap"), genres)
    }

    @Test fun packsOnlyValidFeatureVectorsWithTheirOriginalIndices() {
        val valid = List(AudioFeatureAnalyzer.FEATURE_COUNT) { 0.25f }
        val tracks = listOf(
            Track(id = "a", title = "A", artist = "", mediaUri = "", audioFeatures = valid.dropLast(1)),
            Track(id = "b", title = "B", artist = "", mediaUri = "", audioFeatures = valid),
            Track(id = "c", title = "C", artist = "", mediaUri = "", audioFeatures = valid.toMutableList().apply { set(0, Float.NaN) }),
        )
        val bytes = RecommendationEngine.featureBytes(tracks)
        val buffer = ByteBuffer.wrap(bytes).order(ByteOrder.LITTLE_ENDIAN)
        assertEquals(4 + 128 * 4, bytes.size)
        assertEquals(1, buffer.int)
        repeat(128) { assertEquals(0.25f, buffer.float, 0f) }
    }
}
