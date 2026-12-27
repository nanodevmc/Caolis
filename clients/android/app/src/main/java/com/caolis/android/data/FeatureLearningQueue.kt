package com.caolis.android.data

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.channels.BufferOverflow
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.launch

internal data class FeatureRequest(val trackId: String, val mediaUri: String)

/** Serializes analysis so rapid skips never start several decoders at once. */
internal class FeatureLearningQueue(
    scope: CoroutineScope,
    private val onError: (Exception) -> Unit = {},
    private val onClosed: () -> Unit = {},
    private val learn: suspend (FeatureRequest) -> Unit,
) {
    private val requests = Channel<FeatureRequest>(capacity = 8, onBufferOverflow = BufferOverflow.DROP_OLDEST)
    private val worker = scope.launch {
        try {
            for (request in requests) {
                try {
                    learn(request)
                } catch (cancelled: CancellationException) {
                    throw cancelled
                } catch (error: Exception) {
                    onError(error)
                }
            }
        } finally {
            onClosed()
        }
    }

    fun submit(trackId: String, mediaUri: String): Boolean {
        if (trackId.isBlank() || mediaUri.isBlank()) return false
        return requests.trySend(FeatureRequest(trackId, mediaUri)).isSuccess
    }

    fun close() {
        requests.cancel()
        worker.cancel()
    }
}
