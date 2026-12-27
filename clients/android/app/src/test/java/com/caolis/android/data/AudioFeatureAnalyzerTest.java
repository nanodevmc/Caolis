package com.caolis.android.data;

import static org.junit.Assert.assertTrue;

import org.junit.Test;

public class AudioFeatureAnalyzerTest {
    @Test public void sharedGoCoreExportsPcmAnalysis() throws Exception {
        for (var method : Class.forName("com.caolis.core.Core", false, getClass().getClassLoader()).getMethods()) {
            if (method.getName().equals("analyzePCM")) return;
        }
        assertTrue("Go core must own the shared PCM feature transform", false);
    }
}
