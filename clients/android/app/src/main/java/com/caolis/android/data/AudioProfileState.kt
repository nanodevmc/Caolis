package com.caolis.android.data

internal data class AudioProfileState(val features: List<Float> = emptyList(), val samples: Int = 0) {
    fun record(next: List<Float>): AudioProfileState {
        if (!valid(next)) return this
        // Older imports stored the vector without its sample count.
        val count = if (valid(features)) samples.coerceIn(1, 100) else 0
        val updated = if (features.size != next.size || count == 0) next.toList() else {
            val weight = 1f / (count + 1)
            features.indices.map { index -> features[index] + (next[index] - features[index]) * weight }
        }
        return AudioProfileState(updated, (count + 1).coerceAtMost(100))
    }

    companion object {
        // Transfers contain a vector without its original sample count.
        fun fromTransfer(features: List<Float>): AudioProfileState =
            if (valid(features)) AudioProfileState(features.toList(), 1) else AudioProfileState()

        private fun valid(features: List<Float>): Boolean =
            features.size == AudioFeatureAnalyzer.FEATURE_COUNT && features.all { it.isFinite() && it in 0f..1f }
    }
}
