package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Test

class EarlySkipSessionTest {
    @Test fun weightFallsBetweenFiveAndFifteenSeconds() {
        assertEquals(1.0, earlySkipWeight(5.0, 180.0), 0.0001)
        assertEquals(0.5, earlySkipWeight(10.0, 180.0), 0.0001)
        assertEquals(0.0, earlySkipWeight(15.0, 180.0), 0.0001)
        assertEquals(0.0, earlySkipWeight(8.0, 10.0), 0.0001)
    }

    @Test fun pausesAndRepeatedSeeksDoNotIncreaseThePenalty() {
        val session = EarlySkipSession()
        session.start("a", true, 0)
        session.setPlaying(false, 5_000)
        assertEquals(0.0, session.takeSkip("a", 100.0, 60_000), 0.0001)
        session.setPlaying(true, 60_000)
        assertEquals(0.5, session.takeSkip("a", 100.0, 65_000), 0.0001)
        assertEquals(0.0, session.takeSkip("a", 100.0, 66_000), 0.0001)
    }
}
