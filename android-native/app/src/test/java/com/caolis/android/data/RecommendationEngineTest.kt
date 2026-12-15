package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Test

class RecommendationEngineTest {
    @Test fun likedTrackRanksBeforeUnlikedCandidate() {
        val tracks = listOf(track("a", "B"), track("b", "A", liked = true))
        val ranked = RecommendationEngine.rank(tracks, emptySet(), emptySet(), emptyMap(), emptyMap(), emptyMap(), emptyMap(), emptySet(), null)
        assertEquals("b", ranked.first().id)
    }

    @Test fun acousticProfileMovesSimilarTracksUpTheList() {
        val profile = List(AudioFeatureAnalyzer.FEATURE_COUNT) { if (it in 20..29) 1f else 0f }
        val similar = track("similar", "A").copy(audioFeatures = profile)
        val different = track("different", "B").copy(audioFeatures = List(AudioFeatureAnalyzer.FEATURE_COUNT) { if (it in 90..99) 1f else 0f })
        val ranked = RecommendationEngine.rank(listOf(different, similar), emptySet(), emptySet(), emptyMap(), emptyMap(), emptyMap(), emptyMap(), emptySet(), null, profile)
        assertEquals("similar", ranked.first().id)
    }

    private fun track(id: String, title: String, liked: Boolean = false) = Track(
        id = id,
        title = title,
        artist = "",
        mediaUri = "content://$id",
        liked = liked,
    )
}
