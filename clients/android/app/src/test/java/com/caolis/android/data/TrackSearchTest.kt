package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

class TrackSearchTest {
    private fun track(id: String, title: String, artist: String, uri: String = "") =
        Track(id = id, title = title, artist = artist, mediaUri = uri)

    @Test fun explicitFieldsNeverMatchTheWrongMetadata() {
        val artist = track("1", "Blue Moon", "Villian feat. madk1d", "content://music/1")
        val title = track("2", "Villian", "Other", "content://music/2")
        assertEquals(listOf(artist), TrackSearch.filter(listOf(artist, title), "author:(Villian)"))
        assertEquals(listOf(title), TrackSearch.filter(listOf(artist, title), "song:Villian"))
        assertEquals(listOf(artist), TrackSearch.filter(listOf(artist, title), "author:madk1d song:(Blue Moon)"))
        assertEquals(listOf(artist), TrackSearch.merge(emptyList(), listOf(artist, title), "автор:(Villian)"))
        assertEquals(emptyList<Track>(), TrackSearch.filter(listOf(artist), "author: song:Blue"))
        assertEquals("The Artist Blue Moon live", SearchQuery.parse("live author:(The Artist) song:(Blue Moon)").remoteText)
    }

    @Test fun matchesWordsAcrossFieldsAndNormalizesRussian() {
        val song = track("1", "Звёзды", "Мадк1д")
        assertTrue(TrackSearch.matches(song, "мадк1д звезды"))
        assertFalse(TrackSearch.matches(song, "другая песня"))
    }

    @Test fun prefersPlayableLocalTrackWhenCatalogDuplicatesIt() {
        val local = track("local", "Blue Moon", "Singer", "content://music/1")
        val remote = track("remote", "Blue Moon", "Singer")
        assertEquals(listOf(local), TrackSearch.merge(listOf(local), listOf(remote), "blue moon"))
    }

    @Test fun remoteResultsMustMatchTheQuery() {
        val guest = track("1", "умираю", "kantaa · madk1d", "https://example.org/1")
        val unrelated = track("2", "LOVE FEAT DJ M", "Sencillo", "https://example.org/2")
        assertEquals(listOf(guest), TrackSearch.merge(emptyList(), listOf(unrelated, guest), "madk1d"))
    }

    @Test fun excludesPreviewsAndPrefersFullTracks() {
        val link = track("link", "Blue Moon", "Singer")
        val preview = track("preview", "Blue Moon", "Singer", "https://example.org/preview").copy(preview = true)
        val full = track("full", "Blue Moon", "Singer", "https://example.org/audio")
        assertEquals(emptyList<Track>(), TrackSearch.merge(emptyList(), listOf(link, preview), "blue moon"))
        assertEquals(listOf(full), TrackSearch.merge(emptyList(), listOf(link, preview, full), "blue moon"))
        assertEquals(emptyList<Track>(), TrackSearch.merge(listOf(full.copy(durationSeconds = 34)), emptyList(), ""))
        assertEquals(listOf(full.copy(durationSeconds = 35)), TrackSearch.merge(listOf(full.copy(durationSeconds = 35)), emptyList(), ""))
    }

    @Test fun artistsCanBeSelectedIndividually() {
        val song = track("1", "Song", "Villian feat. madk1d")
        assertEquals(listOf("Villian", "madk1d"), song.artistNames)
        assertTrue(TrackSearch.byArtist(song, "MADK1D"))
        assertFalse(TrackSearch.byArtist(song, "mad"))
        val compact = track("2", "Song", "СМН/madk1d")
        assertEquals(listOf("СМН", "madk1d"), compact.artistNames)
        assertTrue(TrackSearch.byArtist(compact, "madk1d"))
        assertEquals(listOf("AC/DC"), track("3", "Song", "AC/DC").artistNames)
    }

    @Test fun materialIconsDoNotContainOpaqueViewportBackgrounds() {
        val directory = sequenceOf(File("src/main/res/drawable"), File("app/src/main/res/drawable"))
            .first { it.isDirectory }
        val badPaths = directory.listFiles().orEmpty().filter {
            it.extension == "xml" && it.readText().contains("android:pathData=\"M0 0h24v24H0V0z\"")
        }
        assertTrue("Unexpected solid square in $badPaths", badPaths.isEmpty())
    }
}
