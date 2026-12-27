package com.caolis.android.data;

import static org.junit.Assert.assertTrue;

import org.junit.Test;

public class RecommendationEngineTest {
    @Test public void sharedGoCoreOwnsRecommendationRanking() throws Exception {
        for (var method : Class.forName("com.caolis.core.Core", false, getClass().getClassLoader()).getMethods()) {
            if (method.getName().equals("rankTracksJSON")) return;
        }
        assertTrue("Go core must own cross-platform recommendation ranking", false);
    }
}
