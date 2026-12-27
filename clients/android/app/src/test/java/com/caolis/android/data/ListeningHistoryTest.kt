package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Test

class ListeningHistoryTest {
    @Test fun creditsEveryCollaborator() {
        val result = ListeningHistory.summarize(mapOf("a" to 3), mapOf("a" to TrackCredit("Madk1d, Cupsize")))
        assertEquals(mapOf("madk1d" to 3, "cupsize" to 3), result.artists)
    }

    @Test fun combinesLocalAndOnlineCreditsAndIgnoresMissingOrInvalidPlays() {
        val result = ListeningHistory.summarize(
            mapOf("local" to 2, "online" to 3, "missing" to 4, "bad" to -1),
            mapOf(
                "local" to TrackCredit(" Nova ", "Rock", "Russian"),
                "online" to TrackCredit("nova", "Pop", "russian"),
                "bad" to TrackCredit("Other", "Jazz", "English"),
            ),
        )
        assertEquals(mapOf("nova" to 5), result.artists)
        assertEquals(mapOf("rock" to 2, "pop" to 3), result.genres)
        assertEquals(mapOf("russian" to 5), result.languages)
    }

    @Test fun boundsLargeCountsAndIncludesLikedOnlineCredits() {
        val result = ListeningHistory.summarize(
            mapOf("a" to Int.MAX_VALUE, "b" to 1),
            mapOf("a" to TrackCredit("A"), "b" to TrackCredit("A")),
        )
        assertEquals(1_000_000, result.artists["a"])
        val (artists, genres) = RecommendationEngine.likedPreferences(
            emptyList(), emptySet(), listOf(TrackCredit(" Online ", "Rap")),
        )
        assertEquals(setOf("online"), artists)
        assertEquals(setOf("rap"), genres)
    }
}
