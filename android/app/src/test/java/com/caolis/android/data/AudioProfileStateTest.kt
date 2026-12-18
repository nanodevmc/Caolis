package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Test

class AudioProfileStateTest {
    @Test fun importedProfileSurvivesTheNextMeasurement() {
        val imported = AudioProfileState.fromTransfer(List(AudioFeatureAnalyzer.FEATURE_COUNT) { 0.25f })
        val updated = imported.record(List(AudioFeatureAnalyzer.FEATURE_COUNT) { 0.75f })
        assertEquals(1, imported.samples)
        assertEquals(2, updated.samples)
        assertEquals(0.5f, updated.features.first(), 0.0001f)
    }

    @Test fun missingOrInvalidTransfersResetTheProfile() {
        assertEquals(AudioProfileState(), AudioProfileState.fromTransfer(emptyList()))
        assertEquals(AudioProfileState(), AudioProfileState.fromTransfer(listOf(0.5f)))
        val invalid = List(AudioFeatureAnalyzer.FEATURE_COUNT) { Float.NaN }
        assertEquals(AudioProfileState(), AudioProfileState.fromTransfer(invalid))
    }

    @Test fun legacyProfileWithoutSampleCountIsPreserved() {
        val previous = AudioProfileState(List(AudioFeatureAnalyzer.FEATURE_COUNT) { 0.25f }, 0)
        val updated = previous.record(List(AudioFeatureAnalyzer.FEATURE_COUNT) { 0.75f })
        assertEquals(2, updated.samples)
        assertEquals(0.5f, updated.features.first(), 0.0001f)
    }

    @Test fun capsTheSampleCountAndKeepsThePreviousProfile() {
        val previous = AudioProfileState(List(AudioFeatureAnalyzer.FEATURE_COUNT) { 0.25f }, 100)
        val updated = previous.record(List(AudioFeatureAnalyzer.FEATURE_COUNT) { 0.75f })
        assertEquals(100, updated.samples)
        assertEquals(0.25f + 0.5f / 101, updated.features.first(), 0.0001f)
    }

    @Test fun invalidMeasurementsDoNotChangeTheProfile() {
        val previous = AudioProfileState.fromTransfer(List(AudioFeatureAnalyzer.FEATURE_COUNT) { 0.25f })
        assertEquals(previous, previous.record(listOf(0.75f)))
    }
}
