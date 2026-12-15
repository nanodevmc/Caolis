package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ArchiveQueryTest {
    @Test fun emptyTermsReturnNull() {
        assertNull(ArchiveQuery.build("   !! --"))
    }

    @Test fun queryAddsOpenAudioAndCreativeCommonsFilters() {
        assertEquals(
            "mediatype:audio AND format:MP3 AND licenseurl:*creativecommons.org* AND (text:\"jazz\" AND text:\"trio\")",
            ArchiveQuery.build("jazz trio"),
        )
    }

    @Test fun queryCapsLengthAndTermCount() {
        val result = ArchiveQuery.build("one two three four five six seven eight nine")!!
        assertEquals(8, Regex("text:").findAll(result).count())
        assertEquals(8, result.substringAfter("AND (").count { it == '"' } / 2)
    }
}
