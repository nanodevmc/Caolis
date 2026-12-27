package com.caolis.android.cleanup

import android.app.job.JobInfo
import android.app.job.JobParameters
import android.app.job.JobScheduler
import android.app.job.JobService
import android.content.ComponentName
import android.content.Context
import com.caolis.core.Core
import java.io.File
import java.time.Duration
import java.time.ZonedDateTime
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.Executors
import java.util.concurrent.Future
import java.util.concurrent.atomic.AtomicBoolean

internal object CleanupSchedule {
    fun delayMillis(now: ZonedDateTime, lastDay: String?): Long {
        val today = now.toLocalDate()
        val noon = today.atTime(12, 0).atZone(now.zone)
        if (lastDay == today.toString()) return Duration.between(now, noon.plusDays(1)).toMillis().coerceAtLeast(0)
        if (lastDay == null || lastDay < today.minusDays(1).toString() || !now.isBefore(noon)) return 0
        return Duration.between(now, noon).toMillis().coerceAtLeast(0)
    }
}

/** A persisted, one-shot job reschedules itself for local noon after each run. */
class TemporaryCleanup : JobService() {
    private val executor = Executors.newSingleThreadExecutor()
    private class Run {
        val stopped = AtomicBoolean(false)
        lateinit var future: Future<*>
    }
    private val runs = ConcurrentHashMap<Int, Run>()

    override fun onStartJob(params: JobParameters): Boolean {
        val run = Run()
        runs[params.jobId] = run
        run.future = executor.submit {
            var retry = true
            try {
                val prefs = getSharedPreferences(PREFS, MODE_PRIVATE)
                val now = ZonedDateTime.now()
                val last = prefs.getString("day", null)
                if (CleanupSchedule.delayMillis(now, last) == 0L) {
                    if (!Core.cleanTemporaryFiles(File(cacheDir, "http").absolutePath)) return@submit
                    if (run.stopped.get()) return@submit
                    if (!prefs.edit().putString("day", now.toLocalDate().toString()).commit()) return@submit
                }
                if (!run.stopped.get()) retry = !schedule(this, if (params.jobId == FIRST) SECOND else FIRST)
            } catch (_: Exception) {
                // Ask JobScheduler to retry after transient storage failures.
            } finally {
                runs.remove(params.jobId, run)
                if (!run.stopped.get()) jobFinished(params, retry)
            }
        }
        return true
    }

    override fun onStopJob(params: JobParameters): Boolean {
        runs.remove(params.jobId)?.let { it.stopped.set(true); it.future.cancel(true) }
        return true
    }

    override fun onDestroy() {
        runs.values.forEach { it.stopped.set(true); it.future.cancel(true) }
        runs.clear()
        executor.shutdownNow()
        super.onDestroy()
    }

    companion object {
        private const val FIRST = 0xCA01
        private const val SECOND = 0xCA02
        private const val PREFS = "caolis-cleanup"

        fun ensureScheduled(context: Context) {
            val scheduler = context.getSystemService(JobScheduler::class.java) ?: return
            if (scheduler.allPendingJobs.none { it.id == FIRST || it.id == SECOND }) schedule(context, FIRST)
        }

        private fun schedule(context: Context, id: Int): Boolean {
            val scheduler = context.getSystemService(JobScheduler::class.java) ?: return false
            val last = context.getSharedPreferences(PREFS, MODE_PRIVATE).getString("day", null)
            val delay = CleanupSchedule.delayMillis(ZonedDateTime.now(), last)
            val job = JobInfo.Builder(id, ComponentName(context, TemporaryCleanup::class.java))
                .setMinimumLatency(delay).setPersisted(true).build()
            return scheduler.schedule(job) == JobScheduler.RESULT_SUCCESS
        }
    }
}
