package com.caolis.android.data

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Test

class FeatureLearningQueueTest {
    @Test fun processesTracksInOrderAndContinuesAfterFailure() = runBlocking {
        val completed = CompletableDeferred<Unit>()
        val seen = mutableListOf<String>()
        val errors = mutableListOf<String?>()
        val queue = FeatureLearningQueue(this, onError = { errors.add(it.message) }) { request ->
            seen.add(request.trackId)
            if (request.trackId == "bad") error("failed")
            if (request.trackId == "last") completed.complete(Unit)
        }
        queue.submit("first", "file:first")
        queue.submit("bad", "file:bad")
        queue.submit("last", "file:last")
        withTimeout(5_000) { completed.await() }
        queue.close()
        assertEquals(listOf("first", "bad", "last"), seen)
        assertEquals(listOf("failed"), errors)
        assertFalse(queue.submit("late", "file:late"))
    }

    @Test fun retainsNewestRequestsWhenTheWorkerIsBusy() = runBlocking {
        val started = CompletableDeferred<Unit>()
        val release = CompletableDeferred<Unit>()
        val completed = CompletableDeferred<Unit>()
        val seen = mutableListOf<String>()
        val queue = FeatureLearningQueue(this) { request ->
            seen.add(request.trackId)
            if (request.trackId == "first") {
                started.complete(Unit)
                release.await()
            }
            if (request.trackId == "12") completed.complete(Unit)
        }
        queue.submit("first", "file:first")
        withTimeout(5_000) { started.await() }
        for (index in 1..12) queue.submit(index.toString(), "file:$index")
        release.complete(Unit)
        withTimeout(5_000) { completed.await() }
        queue.close()
        assertEquals(listOf("first") + (5..12).map { it.toString() }, seen)
    }

    @Test fun rejectsEmptyRequestsAndCancelsTheWorker() = runBlocking {
        val started = CompletableDeferred<Unit>()
        val closed = CompletableDeferred<Unit>()
        val queue = FeatureLearningQueue(this, onClosed = { closed.complete(Unit) }) {
            started.complete(Unit)
            awaitCancellation()
        }
        assertFalse(queue.submit("", "file:track"))
        assertFalse(queue.submit("track", ""))
        queue.submit("track", "file:track")
        withTimeout(5_000) { started.await() }
        queue.close()
        withTimeout(5_000) { closed.await() }
    }
}
