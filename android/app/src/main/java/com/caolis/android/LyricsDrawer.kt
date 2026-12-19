package com.caolis.android

import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.LongState
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import com.caolis.android.data.AppLogger
import com.caolis.android.data.LyricsRepository
import com.caolis.android.data.SettingsStore
import com.caolis.android.data.Track
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

@Composable
internal fun LyricsDrawer(track: Track, position: LongState, followPlayer: Boolean, text: Copy, onClose: () -> Unit) {
    val context = LocalContext.current
    val ru = remember(context) { SettingsStore(context).language == "ru" }
    var lyrics by remember(track.id) { mutableStateOf<String?>(null) }
    var source by remember(track.id) { mutableStateOf("") }
    var loading by remember(track.id) { mutableStateOf(true) }
    var failed by remember(track.id) { mutableStateOf(false) }
    var editing by remember(track.id) { mutableStateOf(false) }
    var title by remember(track.id) { mutableStateOf(track.displayTitle) }
    var artist by remember(track.id) { mutableStateOf(track.artist) }
    var revision by remember(track.id) { mutableIntStateOf(0) }
    LaunchedEffect(track.id, revision) {
        loading = true
        failed = false
        lyrics = null
        source = ""
        val queryTitle = title.trim()
        val queryArtist = artist.trim()
        val original = queryTitle == track.displayTitle && queryArtist == track.artist
        val result = withContext(Dispatchers.IO) {
            runCatching { LyricsRepository.get(queryTitle, queryArtist, if (original) track.album else "", if (original) track.durationSeconds else 0) }
        }
        lyrics = result.getOrNull()?.text?.take(256 * 1024)
        source = result.getOrNull()?.source.orEmpty()
        failed = result.isFailure
        loading = false
        if (failed) AppLogger.write(context, "WARN", "lyrics lookup failed", result.exceptionOrNull())
    }
    val timed = remember(lyrics) { parseTimedLyrics(lyrics.orEmpty()).take(4096) }
    val plain = remember(lyrics) { if (timed.isEmpty()) lyrics.orEmpty().lineSequence().take(4096).toList() else emptyList() }
    val active by remember(timed, followPlayer) {
        derivedStateOf { if (followPlayer) lyricActiveIndex(timed, position.longValue) else -1 }
    }
    val list = rememberLazyListState()
    LaunchedEffect(active, timed.size) {
        if (active >= 0 && !list.isScrollInProgress) list.animateScrollToItem((active - 2).coerceAtLeast(0))
    }
    Surface(
        modifier = Modifier.fillMaxHeight().widthIn(max = 440.dp).fillMaxWidth(.82f)
            .pointerInput(Unit) { awaitPointerEventScope { while (true) awaitPointerEvent() } },
        color = SurfaceOne,
        shape = RoundedCornerShape(topStart = 24.dp, bottomStart = 24.dp),
    ) {
        Column(
            Modifier.fillMaxHeight().windowInsetsPadding(WindowInsets.safeDrawing).padding(horizontal = 20.dp, vertical = 12.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text(text.lyricsButton, Modifier.weight(1f), fontWeight = FontWeight.SemiBold)
                IconButton(onClick = onClose) { Icon(Icons.Rounded.Close, text.back) }
            }
            Text(track.displayTitle, fontWeight = FontWeight.Bold, maxLines = 2, overflow = TextOverflow.Ellipsis)
            Text(track.artist, color = Muted, maxLines = 2, overflow = TextOverflow.Ellipsis)
            if (editing) {
                OutlinedTextField(title, { title = it }, singleLine = true, label = { Text(if (ru) "Название трека" else "Track title") })
                OutlinedTextField(artist, { artist = it }, singleLine = true, label = { Text(if (ru) "Исполнитель" else "Artist") })
                TextButton(onClick = { editing = false; revision++ }, enabled = title.isNotBlank()) {
                    Text(if (ru) "Найти текст" else "Find lyrics")
                }
                Spacer(Modifier.weight(1f))
            } else if (loading || failed || lyrics.isNullOrBlank()) {
                Column(Modifier.weight(1f)) {
                    Text(when { loading -> text.lyricsLoading; failed -> text.searchFailed; else -> text.lyricsUnavailable }, color = Muted)
                }
            } else {
                LazyColumn(
                    state = list, modifier = Modifier.weight(1f).fillMaxWidth(),
                    verticalArrangement = Arrangement.spacedBy(14.dp),
                ) {
                    if (timed.isNotEmpty()) {
                        itemsIndexed(timed) { index, line ->
                            if (index == active) {
                                val end = timed.getOrNull(index + 1)?.first
                                    ?: (track.durationSeconds * 1000L).takeIf { it > line.first } ?: (line.first + 4000L)
                                val target = ((position.longValue - line.first).toFloat() / (end - line.first).coerceAtLeast(1L)).coerceIn(0f, 1f)
                                val fraction by animateFloatAsState(target, tween(240, easing = LinearEasing), label = "lyric-reveal")
                                val (read, rest) = lyricTextPrefix(line.second, lyricRevealCount(line.second, fraction))
                                Text(buildAnnotatedString {
                                    withStyle(SpanStyle(color = Lime)) { append(read) }
                                    withStyle(SpanStyle(color = Muted)) { append(rest) }
                                }, fontWeight = FontWeight.SemiBold)
                            } else Text(line.second, color = Muted)
                        }
                    } else {
                        items(plain.size) { index -> Text(plain[index], color = Muted) }
                    }
                }
            }
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text(source, Modifier.weight(1f), color = Muted)
                TextButton(onClick = { editing = !editing }) { Text(if (ru) "Запрос" else "Edit search") }
            }
        }
    }
}
