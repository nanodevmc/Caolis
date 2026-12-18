package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Test

class ProfileNameTest {
    @Test fun limitsUnicodeCodePointsWithoutSplittingSurrogates() {
        val name = "я".repeat(47) + "🎵"
        assertEquals(name, (name + "x").limitProfileName())
        assertEquals("two words ", "two words ".limitProfileName())
    }
}
