package com.caolis.android

import android.content.ComponentName
import android.content.SharedPreferences
import android.graphics.Bitmap
import android.media.AudioDeviceCallback
import android.media.AudioDeviceInfo
import android.media.AudioManager
import android.net.Uri
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.text.InputType
import android.widget.EditText
import android.widget.Toast
import androidx.activity.ComponentActivity
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.snap
import androidx.compose.animation.core.tween
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.animation.slideInHorizontally
import androidx.compose.animation.slideOutHorizontally
import androidx.compose.animation.togetherWith
import androidx.compose.animation.animateContentSize
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectVerticalDragGestures
import androidx.compose.foundation.gestures.Orientation
import androidx.compose.foundation.gestures.draggable
import androidx.compose.foundation.gestures.rememberDraggableState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.AccountCircle
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Favorite
import androidx.compose.material.icons.rounded.FavoriteBorder
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Slider
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.withFrameNanos
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.LongState
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.produceState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.SideEffect
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.media3.common.MediaItem
import androidx.media3.common.MediaMetadata
import androidx.media3.common.Player
import androidx.media3.session.MediaController
import androidx.media3.session.SessionCommand
import androidx.media3.session.SessionToken
import androidx.lifecycle.lifecycleScope
import coil.compose.AsyncImage
import com.caolis.android.data.AudioFeatureAnalyzer
import com.caolis.android.data.ArtworkRepository
import com.caolis.android.data.AppLogger
import com.caolis.android.data.LocalAudioRepository
import com.caolis.android.data.OpenAudioRepository
import com.caolis.android.data.RecommendationEngine
import com.caolis.android.data.SettingsStore
import com.caolis.android.data.withCleanArtistSlashes
import com.caolis.android.data.Track
import com.caolis.android.data.MonthSummary
import com.caolis.android.data.TrackSearch
import com.caolis.android.data.ArtistInfo
import com.caolis.android.data.TrackFeatureStore
import com.caolis.android.data.ProfileTransfer
import com.caolis.android.data.ProfileTransferCodec
import com.caolis.android.data.limitProfileName
import com.caolis.android.data.ListeningCounts
import com.caolis.android.data.TrackCredit
import com.caolis.android.playback.PlaybackService
import com.caolis.android.playback.PlaybackSessionStore
import com.caolis.android.playback.AudioRoutePolicy
import com.caolis.android.playback.AudioCache
import com.google.zxing.BarcodeFormat
import com.google.zxing.MultiFormatWriter
import com.journeyapps.barcodescanner.ScanContract
import com.journeyapps.barcodescanner.ScanOptions
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.flow.collect
import java.util.concurrent.Executor
import com.caolis.android.playback.PlaybackWaveform
import com.google.common.util.concurrent.ListenableFuture

internal var Lime by mutableStateOf(Color(0xFFC9F276))
private var DeepLime by mutableStateOf(Color(0xFF8FBD3F))
private val Ink = Color(0xFF11140F)
internal val SurfaceOne = Color(0xFF191D17)
internal val SurfaceTwo = Color(0xFF22271E)
private val HeroSurface = Color(0xFF262E20)
internal val Muted = Color(0xFFA5AD9D)

private data class AudioOutput(val id: Int, val key: String, val label: String)
private val LocalArtistClick = compositionLocalOf<(String) -> Unit> { {} }
private val LocalLyricsClick = compositionLocalOf<(Track) -> Unit> { {} }
private val LocalFeedback = compositionLocalOf<Pair<Set<String>, (Track) -> Unit>?> { null }

class MainActivity : ComponentActivity() {

    private val releases by lazy { ReleaseUpdates(this) }
    private var theme by mutableStateOf("dark-lime")
    private var mediaController by mutableStateOf<MediaController?>(null)
    private var playing by mutableStateOf(false)
    private val playbackPosition = mutableLongStateOf(0L)
    private val playbackDuration = mutableLongStateOf(0L)
    private var nowPlaying by mutableStateOf<Track?>(null)
    private var waveActive by mutableStateOf(false)
    private var analyzedFeatures by mutableStateOf<Pair<String, List<Float>>?>(null)
    private var analysisReadRevision = 0
    private var controllerFuture: ListenableFuture<MediaController>? = null
    private val trackFeatureStore by lazy { TrackFeatureStore(this) }
    private var playQueue: List<Track> = emptyList()
    private val audioManager by lazy { getSystemService(AUDIO_SERVICE) as AudioManager }
    private var audioOutputs by mutableStateOf<List<AudioOutput>>(emptyList())
    private var selectedAudioOutput by mutableStateOf("")
    private var profileImportRevision by mutableIntStateOf(0)
    private var likesRevision by mutableIntStateOf(0)
    private var historyRevision by mutableIntStateOf(0)
    private val likesListener = SharedPreferences.OnSharedPreferenceChangeListener { _, key ->
        if (SettingsStore.isPlayKey(key)) historyRevision++
        if (SettingsStore.isProfileRevisionKey(key)) {
            historyRevision++
            refreshAnalyzedFeatures()
        }
        if (key == SettingsStore.KEY_LIKED || key == SettingsStore.KEY_DISLIKED) {
            likesRevision++
            nowPlaying = nowPlaying?.let { it.copy(liked = it.id in SettingsStore(this).likedIds()) }
        }
    }
    private val profileQrScanner = registerForActivityResult(ScanContract()) { result ->
        val contents = result.contents ?: return@registerForActivityResult
        val digits = ProfileTransferCodec.codeLength(contents)
        if (digits != null) {
            val codeInput = EditText(this).apply {
                hint = if (SettingsStore(this@MainActivity).language == "ru") "Код с исходного устройства" else "Code from the source device"
                inputType = InputType.TYPE_CLASS_NUMBER or InputType.TYPE_NUMBER_VARIATION_PASSWORD
                filters = arrayOf(android.text.InputFilter.LengthFilter(digits))
            }
            android.app.AlertDialog.Builder(this)
                .setTitle(if (SettingsStore(this).language == "ru") "Зашифрованный профиль" else "Encrypted profile")
                .setMessage(if (SettingsStore(this).language == "ru") "Введи $digits-значный одноразовый код, показанный рядом с QR-кодом." else "Enter the $digits-digit one-time code shown beside the QR code.")
                .setView(codeInput)
                .setNegativeButton(if (SettingsStore(this).language == "ru") "Отмена" else "Cancel", null)
                .setPositiveButton(if (SettingsStore(this).language == "ru") "Перенести" else "Import") { _, _ -> importProfile(contents, codeInput.text.toString()) }
                .show()
        } else importProfile(contents)
    }

    private fun importProfile(payload: String, code: String = "") {
        lifecycleScope.launch {
            val profile = withContext(Dispatchers.Default) { ProfileTransferCodec.decode(payload, code) }
            if (profile == null) {
                AppLogger.write(this@MainActivity, "WARN", "profile transfer rejected: invalid code or payload")
                Toast.makeText(this@MainActivity, if (SettingsStore(this@MainActivity).language == "ru") "QR-код или код доступа неверен" else "QR or access code is invalid", Toast.LENGTH_LONG).show()
                return@launch
            }
            SettingsStore(this@MainActivity).importProfile(profile)
            AppLogger.write(this@MainActivity, "INFO", "profile preferences imported")
            profileImportRevision += 1
            Toast.makeText(this@MainActivity, if (SettingsStore(this@MainActivity).language == "ru") "Предпочтения перенесены" else "Preferences imported", Toast.LENGTH_SHORT).show()
        }
    }
    private val audioDeviceCallback = object : AudioDeviceCallback() {
        override fun onAudioDevicesAdded(addedDevices: Array<out AudioDeviceInfo>) = refreshAudioOutputs()
        override fun onAudioDevicesRemoved(removedDevices: Array<out AudioDeviceInfo>) = refreshAudioOutputs()
    }
    private val playbackUiHandler = Handler(Looper.getMainLooper())
    private val playbackUiTicker = object : Runnable {
        override fun run() {
            val controller = mediaController
            if (controller != null) {
                val position = controller.currentPosition.coerceAtLeast(0L)
                val duration = controller.duration.takeIf { it != androidx.media3.common.C.TIME_UNSET }?.coerceAtLeast(0L) ?: 0L
                if (position != playbackPosition.longValue) playbackPosition.longValue = position
                if (duration != playbackDuration.longValue) playbackDuration.longValue = duration
            }
            playbackUiHandler.postDelayed(this, if (controller?.isPlaying == true) 500L else 1_000L)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        AppLogger.write(this, "INFO", "application startup")
        theme = SettingsStore(this).theme
        setContent {
            CaolisTheme(theme) {
                CaolisApp(::play, ::nextTrack, ::previousTrack, ::togglePlayback, ::seekTo, ::selectAudioOutput, ::scanProfileQr, ::appendWaveTracks, audioOutputs, selectedAudioOutput, analyzedFeatures, profileImportRevision, likesRevision, historyRevision, nowPlaying, waveActive, playing, playbackPosition, playbackDuration, theme, ::selectTheme, { moveTaskToBack(true) }, releases::showChangelog, releases::showUpdates)
                releases.DialogHost()
            }
        }
        releases.showNewChangelog()
    }

    private fun selectTheme(value: String) {
        AppLogger.write(this, "INFO", "theme preference updated: $value")
        theme = value
        SettingsStore(this).theme = value
    }

    override fun onResume() {
        super.onResume()
        releases.onResume()
    }

    override fun onStart() {
        super.onStart()
        releases.start()
        getSharedPreferences("caolis", MODE_PRIVATE).registerOnSharedPreferenceChangeListener(likesListener)
        // The media service may have changed preferences while the UI was stopped.
        historyRevision++
        likesRevision++
        refreshAnalyzedFeatures()
        audioManager.registerAudioDeviceCallback(audioDeviceCallback, Handler(Looper.getMainLooper()))
        refreshAudioOutputs()
        playbackUiHandler.removeCallbacks(playbackUiTicker)
        playbackUiHandler.post(playbackUiTicker)
        val token = SessionToken(this, ComponentName(this, PlaybackService::class.java))
        val future = MediaController.Builder(this, token).buildAsync()
        controllerFuture = future
        future.addListener({
            if (controllerFuture !== future) return@addListener
            runCatching {
                mediaController = future.get().also { controller ->
                    controller.addListener(object : Player.Listener {
                        override fun onIsPlayingChanged(isPlaying: Boolean) {
                            playing = isPlaying
                        }

                        override fun onMediaItemTransition(mediaItem: MediaItem?, reason: Int) {
                            val track = mediaItem?.let(::trackFromMediaItem)
                            nowPlaying = track
                            waveActive = mediaItem?.mediaMetadata?.extras?.getBoolean("wave") == true
                            if (reason == Player.MEDIA_ITEM_TRANSITION_REASON_AUTO && !SettingsStore(this@MainActivity).autoplay) controller.pause()
                        }

                        override fun onPlayerError(error: androidx.media3.common.PlaybackException) {
                            AppLogger.write(this@MainActivity, "WARN", "playback failed", error)
                            Toast.makeText(this@MainActivity, if (SettingsStore(this@MainActivity).language == "ru") "Не удалось воспроизвести трек" else "Unable to play this track", Toast.LENGTH_SHORT).show()
                        }
                    })
                    nowPlaying = controller.currentMediaItem?.let(::trackFromMediaItem)
                    waveActive = controller.currentMediaItem?.mediaMetadata?.extras?.getBoolean("wave") == true
                    playing = controller.isPlaying
                    refreshAudioOutputs()
                }
            }.onFailure { AppLogger.write(this, "WARN", "media controller connection failed", it) }
        }, Executor { it.run() })
    }

    override fun onStop() {
        releases.stop()
        getSharedPreferences("caolis", MODE_PRIVATE).unregisterOnSharedPreferenceChangeListener(likesListener)
        playbackUiHandler.removeCallbacks(playbackUiTicker)
        audioManager.unregisterAudioDeviceCallback(audioDeviceCallback)
        controllerFuture?.let(MediaController::releaseFuture)
        controllerFuture = null
        mediaController = null
        super.onStop()
    }

    private fun play(track: Track, queue: List<Track>, wave: Boolean) {
        val controller = mediaController ?: run {
            Toast.makeText(this, if (SettingsStore(this).language == "ru") "Плеер ещё подключается" else "Player is connecting", Toast.LENGTH_SHORT).show()
            return
        }
        if (track.mediaUri.isBlank() || !track.isFullLength) return
        val disliked = SettingsStore(this).dislikedTracks().mapTo(mutableSetOf()) { it.id }
        if (track.id in disliked) {
            Toast.makeText(this, if (SettingsStore(this).language == "ru") "Сначала уберите дизлайк" else "Remove the dislike first", Toast.LENGTH_SHORT).show()
            return
        }
        AppLogger.write(this, "INFO", "playback requested: source=${track.source}, queue_size=${queue.size}, wave=$wave")
        playQueue = (queue + track).filter { it.mediaUri.isNotBlank() && it.isFullLength && it.id !in disliked }.distinctBy { it.id }
        val index = playQueue.indexOfFirst { it.id == track.id }.coerceAtLeast(0)
        controller.apply {
            repeatMode = if (wave) Player.REPEAT_MODE_ALL else Player.REPEAT_MODE_OFF
            setMediaItems(playQueue.map { mediaItem(it, wave) }, index, 0L)
            prepare()
            play()
        }
    }

    @androidx.annotation.OptIn(androidx.media3.common.util.UnstableApi::class)
    private fun appendWaveTracks(tracks: List<Track>) {
        val controller = mediaController ?: return
        if (controller.currentMediaItem?.mediaMetadata?.extras?.getBoolean("wave") != true) return
        val existing = (0 until controller.mediaItemCount).mapTo(mutableSetOf()) { controller.getMediaItemAt(it).mediaId }
        val disliked = SettingsStore(this).dislikedTracks().mapTo(mutableSetOf()) { it.id }
        val added = tracks.filter { it.isFullLength && it.mediaUri.isNotBlank() && it.id !in disliked && existing.add(it.id) }
        if (added.isNotEmpty()) controller.addMediaItems(added.map { mediaItem(it, true) })
    }

    private fun mediaItem(track: Track, wave: Boolean) = MediaItem.Builder()
        .setMediaId(track.id)
        .setUri(track.mediaUri)
        .setCustomCacheKey(AudioCache.keyFor(track.mediaUri, track.source, track.preview))
        .setMediaMetadata(MediaMetadata.Builder()
            .setTitle(track.displayTitle).setArtist(track.artist).setAlbumTitle(track.album)
            .setArtworkUri(track.artworkUri)
            .setExtras(Bundle().apply {
                putString("mediaUri", track.mediaUri)
                putString("source", track.source)
                putString("genre", track.genre)
                putString("language", track.language)
                putInt("durationSeconds", track.durationSeconds)
                putBoolean("preview", track.preview)
                putBoolean("wave", wave)
                putString("pageUri", track.pageUri?.toString())
                putStringArrayList("artists", ArrayList(track.artistNames))
            }).build())
        .build()

    private fun trackFromMediaItem(item: MediaItem): Track {
        playQueue.firstOrNull { it.id == item.mediaId }?.let { return it }
        val meta = item.mediaMetadata
        val extras = meta.extras
        return Track(
            id = item.mediaId, title = meta.title?.toString().orEmpty(), artist = meta.artist?.toString().orEmpty(),
            artists = extras?.getStringArrayList("artists").orEmpty(), album = meta.albumTitle?.toString().orEmpty(),
            genre = extras?.getString("genre").orEmpty(), language = extras?.getString("language").orEmpty(),
            durationSeconds = extras?.getInt("durationSeconds") ?: 0, source = extras?.getString("source").orEmpty(),
            preview = extras?.getBoolean("preview") ?: false,
            pageUri = extras?.getString("pageUri")?.let(Uri::parse),
            mediaUri = extras?.getString("mediaUri").orEmpty(), artworkUri = meta.artworkUri,
            liked = item.mediaId in SettingsStore(this).likedIds(),
        ).withCleanArtistSlashes()
    }

    private fun refreshAnalyzedFeatures() {
        val revision = ++analysisReadRevision
        val id = SettingsStore(this).lastAnalyzedTrackId
        if (id.isBlank() || analyzedFeatures?.first == id) return
        lifecycleScope.launch {
            val features = try {
                withContext(Dispatchers.IO) { trackFeatureStore.get(id) }
            } catch (cancelled: kotlinx.coroutines.CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                AppLogger.write(this@MainActivity, "WARN", "audio feature lookup failed", error)
                emptyList()
            }
            if (revision == analysisReadRevision && features.isNotEmpty()) analyzedFeatures = id to features
        }
    }

    private fun nextTrack() { mediaController?.let { if (it.hasNextMediaItem()) it.seekToNextMediaItem() } }
    private fun previousTrack() { mediaController?.let { if (it.hasPreviousMediaItem()) it.seekToPreviousMediaItem() } }

    private fun togglePlayback() {
        mediaController?.let { controller ->
            if (controller.isPlaying) controller.pause() else controller.play()
            playing = controller.isPlaying
        }
    }

    private fun setVolume(value: Float) {
        mediaController?.volume = value.coerceIn(0f, 1f)
    }

    private fun seekTo(positionMs: Long) {
        val duration = mediaController?.duration?.takeIf { it != androidx.media3.common.C.TIME_UNSET } ?: return
        val target = positionMs.coerceIn(0L, duration.coerceAtLeast(0L))
        mediaController?.seekTo(target)
        playbackPosition.longValue = target
    }

    private fun refreshAudioOutputs() {
        val settings = SettingsStore(this)
        val outputs = audioManager.getDevices(AudioManager.GET_DEVICES_OUTPUTS).map { device ->
            AudioOutput(device.id, PlaybackService.audioDeviceKey(device), device.productName.toString().ifBlank { audioDeviceLabel(device.type) })
        }
        audioOutputs = outputs
        val preferred = settings.audioOutputKey
        selectedAudioOutput = preferred.takeIf { key -> key == AudioRoutePolicy.SYSTEM || outputs.any { it.key == key } }.orEmpty()
        val id = when {
            preferred.isBlank() -> PlaybackService.AUTO_AUDIO_DEVICE_ID
            preferred == AudioRoutePolicy.SYSTEM -> PlaybackService.DEFAULT_AUDIO_DEVICE_ID
            else -> outputs.firstOrNull { it.key == preferred }?.id ?: PlaybackService.DEFAULT_AUDIO_DEVICE_ID
        }
        sendAudioOutputCommand(id)
    }

    private fun selectAudioOutput(key: String) {
        selectedAudioOutput = key
        SettingsStore(this).audioOutputKey = key
        val id = when (key) {
            "" -> PlaybackService.AUTO_AUDIO_DEVICE_ID
            AudioRoutePolicy.SYSTEM -> PlaybackService.DEFAULT_AUDIO_DEVICE_ID
            else -> audioOutputs.firstOrNull { it.key == key }?.id ?: PlaybackService.DEFAULT_AUDIO_DEVICE_ID
        }
        sendAudioOutputCommand(id)
    }

    private fun sendAudioOutputCommand(id: Int) {
        mediaController?.sendCustomCommand(
            PlaybackService.SELECT_AUDIO_OUTPUT,
            Bundle().apply { putInt(PlaybackService.EXTRA_AUDIO_DEVICE_ID, id) },
        )
    }

    private fun scanProfileQr() {
        profileQrScanner.launch(
            ScanOptions()
                .setDesiredBarcodeFormats(ScanOptions.QR_CODE)
                .setPrompt(if (SettingsStore(this).language == "ru") "Сканируй QR профиля Caolis" else "Scan a Caolis profile QR")
                .setBeepEnabled(false)
                .setBarcodeImageEnabled(false)
                .setOrientationLocked(false),
        )
    }

    private fun audioDeviceLabel(type: Int): String {
        val ru = SettingsStore(this).language == "ru"
        return when (type) {
            AudioDeviceInfo.TYPE_BUILTIN_SPEAKER -> if (ru) "Динамик телефона" else "Phone speaker"
            AudioDeviceInfo.TYPE_BUILTIN_EARPIECE -> if (ru) "Разговорный динамик" else "Phone earpiece"
            AudioDeviceInfo.TYPE_WIRED_HEADPHONES, AudioDeviceInfo.TYPE_WIRED_HEADSET -> if (ru) "Проводные наушники" else "Wired headphones"
            AudioDeviceInfo.TYPE_BLUETOOTH_A2DP, AudioDeviceInfo.TYPE_BLE_HEADSET, AudioDeviceInfo.TYPE_BLE_SPEAKER -> if (ru) "Bluetooth аудио" else "Bluetooth audio"
            AudioDeviceInfo.TYPE_USB_DEVICE, AudioDeviceInfo.TYPE_USB_HEADSET -> if (ru) "USB аудио" else "USB audio"
            else -> if (ru) "Аудиоустройство" else "Audio device"
        }
    }
}

private enum class Page { HOME, SEARCH, MY_WAVE, FULL_PLAYER, SETTINGS, PROFILE, ARTIST }
private data class Destination(val page: Page, val artist: String? = null)

@androidx.annotation.OptIn(androidx.media3.common.util.UnstableApi::class)
@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun CaolisApp(
    onPlay: (Track, List<Track>, Boolean) -> Unit,
    onNextTrack: () -> Unit,
    onPreviousTrack: () -> Unit,
    onTogglePlayback: () -> Unit,
    onSeekTo: (Long) -> Unit,
    onSelectAudioOutput: (String) -> Unit,
    onScanProfileQr: () -> Unit,
    onWaveTracks: (List<Track>) -> Unit,
    audioOutputs: List<AudioOutput>,
    selectedAudioOutput: String,
    analyzedFeatures: Pair<String, List<Float>>?,
    profileImportRevision: Int,
    likesRevision: Int,
    historyRevision: Int,
    nowPlaying: Track?,
    waveActive: Boolean,
    isPlaying: Boolean,
    playbackPosition: LongState,
    playbackDuration: LongState,
    theme: String,
    onTheme: (String) -> Unit,
    onBackground: () -> Unit,
    onShowChangelog: () -> Unit,
    onShowUpdates: () -> Unit,
) {
    val context = LocalContext.current
    val store = remember { SettingsStore(context) }
    val localRepository = remember { LocalAudioRepository(context) }
    val onlineRepository = remember { OpenAudioRepository() }
    var language by remember { mutableStateOf(store.language) }
    val navigation = remember { mutableStateListOf(Destination(Page.HOME)) }
    var lyricsTrack by remember { mutableStateOf<Track?>(null) }
    var lyricsVisible by remember { mutableStateOf(false) }
    var lyricsFollowPlayer by remember { mutableStateOf(false) }
    fun openLyrics(track: Track) {
        lyricsFollowPlayer = nowPlaying?.id == track.id
        lyricsTrack = track
        lyricsVisible = true
    }
    LaunchedEffect(nowPlaying?.id, lyricsFollowPlayer) {
        if (lyricsFollowPlayer && nowPlaying != null) lyricsTrack = nowPlaying
    }
    val fullPlayer = navigation.last().page == Page.FULL_PLAYER
    val destination = if (fullPlayer && navigation.size > 1) navigation[navigation.lastIndex - 1] else navigation.last()
    val page = destination.page
    fun navigate(target: Page, artist: String? = null) {
        lyricsVisible = false
        val next = Destination(target, artist)
        if (navigation.last() != next) navigation.add(next)
    }
    fun selectTab(target: Page) {
        lyricsVisible = false
        navigation.clear()
        navigation.add(Destination(Page.HOME))
        if (target != Page.HOME) navigation.add(Destination(target))
    }
    fun goBack() {
        lyricsVisible = false
        if (navigation.size > 1) navigation.removeAt(navigation.lastIndex) else onBackground()
    }
    var library by remember { mutableStateOf<List<Track>>(emptyList()) }
    var online by remember { mutableStateOf<List<Track>>(emptyList()) }
    var discovered by remember { mutableStateOf<List<Track>>(emptyList()) }
    val discoveryTimes = remember { mutableMapOf<List<String>, Long>() }
    var query by remember { mutableStateOf("") }
    var scanning by remember { mutableStateOf(false) }
    var searching by remember { mutableStateOf(false) }
    var searchError by remember { mutableStateOf(false) }
    var searchRevision by remember { mutableIntStateOf(0) }
    var selectedFolder by remember { mutableStateOf(store.folderUri?.let(Uri::parse)) }
    var artistInfo by remember(destination.artist) { mutableStateOf<ArtistInfo?>(null) }
    var artistTracks by remember(destination.artist) { mutableStateOf<List<Track>>(emptyList()) }
    var artistLoading by remember(destination.artist) { mutableStateOf(false) }
    var autoplay by remember { mutableStateOf(store.autoplay) }
    var onboardingStep by remember { mutableIntStateOf(0) }
    var showOnboarding by remember { mutableStateOf(!store.onboardingComplete) }
    var profileName by remember { mutableStateOf(store.profileName) }
    val text = copy(language)

    LaunchedEffect(profileImportRevision) { profileName = store.profileName }
    var feedbackRevision by remember { mutableIntStateOf(0) }
    val dislikedTracks = remember(likesRevision, feedbackRevision) { store.dislikedTracks() }
    LaunchedEffect(likesRevision, feedbackRevision) {
        val liked = store.likedIds()
        fun updated(tracks: List<Track>) = tracks.map { if (it.liked == (it.id in liked)) it else it.copy(liked = it.id in liked) }
        library = updated(library)
        online = updated(online)
        artistTracks = updated(artistTracks)
    }

    LaunchedEffect(analyzedFeatures) {
        val (id, features) = analyzedFeatures ?: return@LaunchedEffect
        library = library.map { if (it.id == id) it.copy(audioFeatures = features) else it }
        online = online.map { if (it.id == id) it.copy(audioFeatures = features) else it }
    }
    val folderPicker = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocumentTree()) { uri ->
        if (uri != null) {
            runCatching {
                context.contentResolver.takePersistableUriPermission(
                    uri,
                    android.content.Intent.FLAG_GRANT_READ_URI_PERMISSION,
                )
            }
            selectedFolder = uri
            store.folderUri = uri.toString()
        }
    }

    LaunchedEffect(selectedFolder) {
        val folder = selectedFolder ?: return@LaunchedEffect
        scanning = true
        library = localRepository.scan(folder, store.likedIds(), store.playCounts())
        scanning = false
    }

    LaunchedEffect(page, query, searchRevision) {
        if (page != Page.SEARCH || query.trim().length < 2) {
            online = emptyList()
            searching = false
            searchError = false
            return@LaunchedEffect
        }
        online = emptyList()
        searching = true
        searchError = false
        delay(300)
        val parts = mutableMapOf<String, List<Track>>()
        var failures = 0
        onlineRepository.search(query, store.likedIds()).collect { part ->
            parts[part.source] = part.tracks
            if (part.failed) failures++
            online = OpenAudioRepository.SOURCES.flatMap { parts[it].orEmpty() }
            searchError = failures == OpenAudioRepository.SOURCES.size
        }
        searching = false
    }

    LaunchedEffect(destination.artist, language) {
        val name = destination.artist ?: return@LaunchedEffect
        artistLoading = true
        val parts = mutableMapOf<String, List<Track>>()
        launch {
            try {
                artistInfo = onlineRepository.artistInfo(name, language)
            } catch (cancelled: kotlinx.coroutines.CancellationException) {
                throw cancelled
            } catch (error: Exception) {
                AppLogger.write(context, "WARN", "artist lookup failed", error)
            }
        }
        onlineRepository.search(name, store.likedIds(), artist = true).collect { part ->
            parts[part.source] = part.tracks.filter { TrackSearch.byArtist(it, name) }
            artistTracks = OpenAudioRepository.SOURCES.flatMap { parts[it].orEmpty() }
        }
        artistLoading = false
    }

    val history by produceState(ListeningCounts(), library, historyRevision) {
        value = withContext(Dispatchers.IO) { store.listeningCounts(library) }
    }
    val months by produceState(emptyList<MonthSummary>(), historyRevision) {
        value = withContext(Dispatchers.IO) { store.monthlySummaries() }
    }
    val waveCredits = remember { PlaybackSessionStore(context).loadWaveArtists().toMutableList() }
    val currentArtists = remember(nowPlaying?.id, waveActive) {
        if (nowPlaying == null) return@remember emptyList()
        val names = if (waveActive) {
            if (waveCredits.isEmpty()) RecommendationEngine.discoverySeeds(emptyList(), mergeCounts(store.artistPlays(), history.artists), nowPlaying)
            else RecommendationEngine.advanceWaveArtists(waveCredits, nowPlaying)
        } else nowPlaying?.artistNames.orEmpty()
        waveCredits.clear()
        if (waveActive) waveCredits.addAll(names)
        names
    }
    val discoverySeeds = remember(library, history, profileImportRevision, feedbackRevision, nowPlaying?.id, currentArtists) {
        RecommendationEngine.discoverySeeds(library, mergeCounts(store.artistPlays(), history.artists),
            nowPlaying?.copy(artists = currentArtists), store.artistRatings())
    }
    LaunchedEffect(page, waveActive, discoverySeeds) {
        if ((!waveActive && page != Page.MY_WAVE) || discoverySeeds.isEmpty()) return@LaunchedEffect
        val last = discoveryTimes[discoverySeeds] ?: 0L
        if (System.currentTimeMillis() - last < 15 * 60 * 1000L) return@LaunchedEffect
        try {
            val tracks = onlineRepository.discover(discoverySeeds, store.likedIds())
            if (tracks.isNotEmpty()) {
                discovered = RecommendationEngine.mergeCandidates(tracks, discovered).take(1000)
                if (waveActive) onWaveTracks(tracks)
            }
            if (discoveryTimes.size >= 64) discoveryTimes.clear()
            discoveryTimes[discoverySeeds] = System.currentTimeMillis()
        } catch (cancelled: kotlinx.coroutines.CancellationException) {
            throw cancelled
        } catch (error: Exception) {
            discoveryTimes[discoverySeeds] = System.currentTimeMillis()
            AppLogger.write(context, "WARN", "recommendation discovery failed", error)
        }
    }
    val visibleLocal by produceState(library, library, discovered, page, nowPlaying?.id, analyzedFeatures, dislikedTracks, likesRevision, profileImportRevision, history, feedbackRevision) {
        value = if (page == Page.HOME || page == Page.MY_WAVE) withContext(Dispatchers.Default) {
            val (likedArtists, likedGenres) = RecommendationEngine.likedPreferences(library, store.likedIds(), store.likedCredits())
            RecommendationEngine.rank(
                tracks = RecommendationEngine.mergeCandidates(library, discovered),
                likedArtists = store.preferredArtists() + likedArtists,
                likedGenres = store.preferredGenres() + likedGenres,
                artistPlays = mergeCounts(store.artistPlays(), history.artists),
                genrePlays = mergeCounts(store.genrePlays(), history.genres),
                languagePlays = mergeCounts(store.languagePlays(), history.languages),
                trackPlays = store.playCounts(), recentlyPlayed = emptySet(), currentTrackId = nowPlaying?.id,
                currentArtists = currentArtists,
                artistRatings = store.artistRatings(),
                earlySkips = store.earlySkipSignals(),
                audioProfile = store.audioProfile(),
                dislikedTracks = dislikedTracks,
            )
        } else library
    }
    val searchLocal by produceState(emptyList<Track>(), library, query, page) {
        value = if (page == Page.SEARCH) withContext(Dispatchers.Default) { TrackSearch.filter(library, query) } else emptyList()
    }
    val searchResults by produceState(emptyList<Track>(), searchLocal, online, query) {
        value = withContext(Dispatchers.Default) { TrackSearch.merge(searchLocal, online, query) }
    }
    val artistResults by produceState(emptyList<Track>(), library, artistTracks, destination.artist) {
        val name = destination.artist
        value = if (name == null) emptyList() else withContext(Dispatchers.Default) {
            TrackSearch.merge(library.filter { TrackSearch.byArtist(it, name) }, artistTracks, name)
        }
    }
    fun like(track: Track) {
        toggleLike(track, store,
            onLibrary = { t, liked -> library = library.map { if (it.id == t.id) it.copy(liked = liked) else it } },
            onOnline = { t, liked ->
                online = online.map { if (it.id == t.id) it.copy(liked = liked) else it }
                discovered = discovered.map { if (it.id == t.id) it.copy(liked = liked) else it }
                artistTracks = artistTracks.map { if (it.id == t.id) it.copy(liked = liked) else it }
            },
        )
    }

    BackHandler {
        if (showOnboarding) {
            store.onboardingComplete = true
            showOnboarding = false
        } else goBack()
    }
    CompositionLocalProvider(
        LocalArtistClick provides { name -> navigate(Page.ARTIST, name) },
        LocalLyricsClick provides ::openLyrics,
        LocalFeedback provides (dislikedTracks.mapTo(mutableSetOf(), Track::id) to { track: Track ->
            store.setDisliked(track, dislikedTracks.none { it.id == track.id })
            feedbackRevision++
        }),
    ) {
    Box(Modifier.fillMaxSize()) {
    Scaffold(
        contentWindowInsets = WindowInsets.navigationBars,
        topBar = {
            TopAppBar(
                title = {
                    if (page == Page.SEARCH) {
                        OutlinedTextField(
                            value = query,
                            onValueChange = { query = it },
                            modifier = Modifier.fillMaxWidth(),
                            singleLine = true,
                            placeholder = { Text(if (language == "ru") "Поиск треков" else "Search tracks") },
                            leadingIcon = { Icon(Icons.Rounded.Search, null) },
                        )
                    } else if (page == Page.ARTIST) {
                        Text(destination.artist.orEmpty(), maxLines = 1, overflow = TextOverflow.Ellipsis)
                    } else {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            CaolisMark(Modifier.size(34.dp))
                            Spacer(Modifier.width(10.dp))
                            Column {
                                Text("Caolis", fontWeight = FontWeight.SemiBold, fontSize = 19.sp)
                                Text(text.tagline, color = Muted, fontSize = 11.sp)
                            }
                        }
                    }
                },
                actions = {
                    if (page != Page.SETTINGS && page != Page.PROFILE && page != Page.ARTIST) {
                        IconButton(onClick = { navigate(Page.PROFILE) }) { Icon(Icons.Rounded.AccountCircle, text.profile) }
                        IconButton(onClick = { navigate(Page.SETTINGS) }) { Icon(Icons.Rounded.Settings, text.settings) }
                    } else {
                        IconButton(onClick = ::goBack) { Icon(Icons.AutoMirrored.Rounded.ArrowBack, text.back) }
                    }
                },
            )
        },
        bottomBar = {
            Column {
                if (nowPlaying != null) PlayerDock(nowPlaying, isPlaying, playbackPosition, playbackDuration, onSeekTo, onPreviousTrack, onTogglePlayback, onNextTrack, onOpen = { navigate(Page.FULL_PLAYER) })
                if (page in listOf(Page.HOME, Page.SEARCH, Page.MY_WAVE)) {
                    NavigationBar(containerColor = SurfaceOne) {
                        listOf(
                            Triple(Page.HOME, text.home, Icons.Rounded.Home),
                            Triple(Page.SEARCH, if (language == "ru") "Поиск" else "Search", Icons.Rounded.Search),
                            Triple(Page.MY_WAVE, text.myWave, CaolisIcons.GraphicEq),
                        ).forEach { (target, label, icon) ->
                            NavigationBarItem(
                                selected = page == target,
                                onClick = { selectTab(target) },
                                icon = { Icon(icon, null) },
                                label = { Text(label, maxLines = 1) },
                            )
                        }
                    }
                }
            }
        },
        containerColor = Ink,
    ) { padding ->
        AnimatedContent(
            targetState = page,
            transitionSpec = {
                (fadeIn(tween(180)) + slideInHorizontally(tween(220, easing = CubicBezierEasing(.2f, 0f, 0f, 1f))) { it / 12 }) togetherWith
                    (fadeOut(tween(120)) + slideOutHorizontally(tween(180)) { -it / 20 })
            },
            label = "page-navigation",
        ) { screen ->
        when (screen) {
            Page.HOME -> HomeScreen(padding, library, visibleLocal, text, scanning, onPickFolder = { folderPicker.launch(selectedFolder) }, onPlay = { onPlay(it, library, false) }, onLike = { track ->
                val next = !track.liked
                store.setLiked(track.id, next, TrackCredit(track.artist, track.genre, track.language))
                library = library.map { if (it.id == track.id) it.copy(liked = next) else it }
            })
            Page.SEARCH -> TrackScreen(
                padding, text, if (language == "ru") "Все треки" else "All tracks", searchResults,
                if (searchError) text.searchFailed else if (query.length < 2) {
                    if (language == "ru") "Ищи в медиатеке и онлайн" else "Search your library and online"
                } else text.noOnlineResults,
                text.addMusic, onPickFolder = { folderPicker.launch(selectedFolder) }, showFolderAction = query.isBlank(),
                onPlay = { onPlay(it, searchResults, false) }, onLike = ::like, searching = searching,
                onRetry = if (query.length >= 2 && searchError) ({ searchRevision++ }) else null,
            )
            Page.MY_WAVE -> MyWaveScreen(padding, visibleLocal, text, isPlaying,
                onPlayTrack = { onPlay(it, visibleLocal, true) }, onLikeTrack = ::like,
                onStartWave = { if (visibleLocal.isNotEmpty()) onPlay(visibleLocal.first(), visibleLocal, true) },
                onOpenPlayer = { if (nowPlaying != null) navigate(Page.FULL_PLAYER) }, language = language,
                explain = { track ->
                    val (artists, genres) = RecommendationEngine.likedPreferences(library, store.likedIds(), store.likedCredits())
                    val ratedArtists = store.artistRatings().filterValues { it == 1 }.keys
                    val reasons = RecommendationEngine.explain(track, store.preferredArtists() + artists + ratedArtists, store.preferredGenres() + genres,
                        mergeCounts(store.artistPlays(), history.artists), mergeCounts(store.genrePlays(), history.genres),
                        mergeCounts(store.languagePlays(), history.languages), RecommendationEngine.soundMatches(track.audioFeatures, store.audioProfile()))
                    reasons.map { reasonText(it, language) }
                })
            Page.FULL_PLAYER -> Unit
            Page.ARTIST -> ArtistScreen(padding, destination.artist.orEmpty(), artistInfo, artistResults, artistLoading, text,
                rating = remember(destination.artist, feedbackRevision, profileImportRevision) { store.artistRatings()[destination.artist.orEmpty().trim().lowercase()] ?: 0 },
                onRate = { rating -> store.setArtistRating(destination.artist.orEmpty(), rating); feedbackRevision++ },
                onPlay = { onPlay(it, artistResults, false) }, onLike = ::like)
            Page.SETTINGS -> SettingsScreen(
                padding = padding, language = language, theme = theme, autoplay = autoplay, text = text,
                scanning = scanning, hasFolder = selectedFolder != null, audioOutputs = audioOutputs,
                selectedAudioOutput = selectedAudioOutput, audioFeatureSamples = store.audioFeatureSamples(),
                audioFeatureCount = store.audioProfile().size,
                languageStats = mergeCounts(store.languagePlays(), history.languages).toList().sortedByDescending { it.second }.take(3).joinToString(" · ") { "${it.first} (${it.second})" },
                onSelectAudioOutput = onSelectAudioOutput, onLanguage = { language = it; store.language = it },
                onTheme = onTheme, onAutoplay = { autoplay = it; store.autoplay = it },
                onPickFolder = { folderPicker.launch(selectedFolder) },
                onShowChangelog = onShowChangelog, onShowUpdates = onShowUpdates,
            )
            Page.PROFILE -> ProfileScreen(
                padding = padding,
                text = text,
                profileName = profileName,
                months = months, language = language,
                profilePayload = remember(library, profileName, analyzedFeatures, profileImportRevision, history, likesRevision) { profilePayload(profileName, library, store, history) },
                onSaveProfile = { name -> store.profileName = name.trim().limitProfileName(); profileName = store.profileName },
                onScanProfile = onScanProfileQr,
            )
        }
        }
    }
    AnimatedVisibility(
        visible = fullPlayer,
        enter = slideInVertically(tween(280, easing = CubicBezierEasing(.2f, 0f, 0f, 1f))) { it } + fadeIn(tween(180)),
        exit = slideOutVertically(tween(220, easing = CubicBezierEasing(.4f, 0f, 1f, 1f))) { it } + fadeOut(tween(180)),
        modifier = Modifier.fillMaxSize(),
    ) {
        Box(Modifier.fillMaxSize().background(Ink).windowInsetsPadding(WindowInsets.safeDrawing)) {
            CompositionLocalProvider(LocalContentColor provides Color(0xFFEDF2E5)) {
            FullPlayerScreen(PaddingValues(), nowPlaying, isPlaying, playbackPosition, playbackDuration, text,
                onBack = ::goBack, onSeek = onSeekTo, onPrevious = onPreviousTrack, onToggle = onTogglePlayback, onNext = onNextTrack)
            }
        }
    }
    Box(Modifier.fillMaxSize(), contentAlignment = Alignment.CenterEnd) {
        AnimatedVisibility(
            visible = lyricsVisible,
            enter = slideInHorizontally(tween(220, easing = CubicBezierEasing(.2f, 0f, 0f, 1f))) { it },
            exit = slideOutHorizontally(tween(200, easing = CubicBezierEasing(.4f, 0f, 1f, 1f))) { it },
        ) {
            lyricsTrack?.let { track ->
                LyricsDrawer(
                    track = track, position = playbackPosition, followPlayer = lyricsFollowPlayer,
                    text = text, onClose = { lyricsVisible = false },
                )
            }
        }
    }
    BackHandler(enabled = lyricsVisible) { lyricsVisible = false }
    if (showOnboarding) {
        OnboardingScreen(
            step = onboardingStep,
            text = text,
            onNext = {
                if (onboardingStep >= 2) {
                    store.onboardingComplete = true
                    showOnboarding = false
                } else onboardingStep += 1
            },
            onSkip = {
                store.onboardingComplete = true
                showOnboarding = false
            },
        )
    }
    }
    }
}

private fun mergeCounts(first: Map<String, Int>, second: Map<String, Int>): Map<String, Int> =
    (first.keys + second.keys).associateWith { key -> (first[key].orZero().toLong() + second[key].orZero()).coerceAtMost(1_000_000L).toInt() }

private fun Int?.orZero() = this ?: 0

private fun reasonText(reason: RecommendationEngine.Reason, language: String): String {
    val ru = language == "ru"
    return when (reason.kind) {
        "liked" -> if (ru) "Тебе нравится этот трек" else "You liked this track"
        "artistPreferred" -> if (ru) "Тебе нравится ${reason.value}" else "You like ${reason.value}"
        "artistPlays", "genrePlays", "languagePlays" -> if (ru) "${reason.value} · прослушиваний: ${reason.count}" else "${reason.value} · ${reason.count} plays"
        "genrePreferred" -> if (ru) "Тебе нравится жанр ${reason.value}" else "You like the genre ${reason.value}"
        "sound" -> if (ru) "Звучание похоже на твой музыкальный профиль" else "Its sound is close to your listening profile"
        else -> if (ru) "Находка из твоей медиатеки" else "A discovery from your library"
    }
}

private fun toggleLike(
    track: Track,
    store: SettingsStore,
    onLibrary: (Track, Boolean) -> Unit,
    onOnline: (Track, Boolean) -> Unit,
) {
    val liked = !track.liked
    store.setLiked(track.id, liked, TrackCredit(track.artist, track.genre, track.language))
    onLibrary(track, liked)
    onOnline(track, liked)
}

@Composable
private fun MyWaveScreen(padding: PaddingValues, tracks: List<Track>, text: Copy, playing: Boolean, onPlayTrack: (Track) -> Unit, onLikeTrack: (Track) -> Unit, onStartWave: () -> Unit, onOpenPlayer: () -> Unit, language: String, explain: (Track) -> List<String>) {
    var explanation by remember { mutableStateOf<List<String>?>(null) }
    LazyColumn(Modifier.fillMaxSize().padding(padding), contentPadding = PaddingValues(18.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        item {
            Card(colors = CardDefaults.cardColors(containerColor = SurfaceTwo), shape = RoundedCornerShape(28.dp)) {
                Column(Modifier.fillMaxWidth().background(HeroSurface).padding(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    Text(text.myWave, color = Lime, fontSize = 14.sp, fontWeight = FontWeight.Medium)
                    Text(text.waveHint, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.SemiBold)
                    Text(if (language == "ru") "Для поиска треков имена исполнителей передаются в Zaycev.net."
                        else "Artist names are used to find tracks on Zaycev.net.", color = Muted, fontSize = 12.sp)
                    Waveform(Modifier.fillMaxWidth().height(100.dp), playing)
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        Button(onClick = onStartWave, enabled = tracks.isNotEmpty(), colors = ButtonDefaults.buttonColors(containerColor = Lime, contentColor = Ink)) {
                            Icon(Icons.Rounded.PlayArrow, null); Spacer(Modifier.width(6.dp)); Text(text.playWave)
                        }
                        OutlinedButton(onClick = onOpenPlayer) { Text(text.nowPlaying) }
                    }
                }
            }
        }
        item { SectionTitle(text.forYou, text.recommendationHint) }
        if (tracks.isEmpty()) item { EmptyLibraryCard(text, false) }
        items(tracks, key = { "wave-${it.id}" }) { track ->
            TrackLine(track, text, onPlayTrack, onLike = { onLikeTrack(track) },
                onExplain = { explanation = listOf(track.title) + explain(track) })
        }
    }
    explanation?.let { lines ->
        AlertDialog(onDismissRequest = { explanation = null }, containerColor = SurfaceTwo,
            title = { Text(if (language == "ru") "Почему этот трек?" else "Why this track?") },
            text = { Column(Modifier.verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(8.dp)) { lines.forEach { Text(it) } } },
            confirmButton = { TextButton(onClick = { explanation = null }) { Text(text.back) } })
    }
}

@Composable
private fun FullPlayerScreen(padding: PaddingValues, track: Track?, playing: Boolean, position: LongState, duration: LongState, text: Copy, onBack: () -> Unit, onSeek: (Long) -> Unit, onPrevious: () -> Unit, onToggle: () -> Unit, onNext: () -> Unit) {
    val positionMs = position.longValue
    val durationMs = duration.longValue
    val context = LocalContext.current
    val onLyrics = LocalLyricsClick.current
    val density = LocalDensity.current
    val collapseThreshold = with(density) { 72.dp.toPx() }
    var dragOffset by remember { mutableFloatStateOf(0f) }
    var draggingPlayer by remember { mutableStateOf(false) }
    val animatedOffset by animateFloatAsState(dragOffset, if (draggingPlayer) snap() else tween(220), label = "player-collapse")
    val dragState = rememberDraggableState { delta -> dragOffset = (dragOffset + delta).coerceAtLeast(0f) }
    val ru = SettingsStore(context).language == "ru"
    Column(Modifier.fillMaxSize().graphicsLayer { translationY = animatedOffset }.draggable(
        state = dragState, orientation = Orientation.Vertical,
        onDragStarted = { draggingPlayer = true },
        onDragStopped = { velocity ->
            draggingPlayer = false
            if (dragOffset > collapseThreshold || velocity > 900f) onBack() else dragOffset = 0f
        },
    ).padding(padding).padding(horizontal = 24.dp, vertical = 10.dp), verticalArrangement = Arrangement.SpaceBetween, horizontalAlignment = Alignment.CenterHorizontally) {
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            IconButton(onClick = onBack) { Icon(Icons.AutoMirrored.Rounded.ArrowBack, text.back) }
            Text(text.nowPlaying, color = Lime, fontSize = 14.sp, fontWeight = FontWeight.Medium)
            Spacer(Modifier.size(48.dp))
        }
        Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(18.dp)) {
            AnimatedContent(
                targetState = track, contentKey = { it?.id },
                modifier = Modifier.widthIn(max = 260.dp).fillMaxWidth().aspectRatio(1f),
                transitionSpec = { fadeIn(tween(220)) togetherWith fadeOut(tween(140)) },
                label = "player-artwork",
            ) { current ->
                if (current != null) TrackArtwork(current, Modifier.fillMaxSize())
                else Surface(Modifier.fillMaxSize(), shape = RoundedCornerShape(28.dp), color = SurfaceTwo) {
                    Box(contentAlignment = Alignment.Center) { Icon(CaolisIcons.GraphicEq, null, tint = Lime, modifier = Modifier.size(56.dp)) }
                }
            }
            Waveform(Modifier.fillMaxWidth().height(52.dp), playing)
            Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                Text(track?.displayTitle ?: text.myWave, color = Color(0xFFEDF2E5), style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                if (track != null) ArtistLinks(track)
                if (track?.preview == true) {
                    Text(if (ru) "Превью трека" else "Track preview", color = Muted, fontSize = 12.sp)
                    track.pageUri?.let { uri ->
                        TextButton(onClick = { openExternal(context, uri) }) {
                            Icon(CaolisIcons.OpenInNew, null); Spacer(Modifier.width(6.dp))
                            Text(if (ru) "Полный трек на ${track.source}" else "Full track on ${track.source}")
                        }
                    }
                }
            }
            OutlinedButton(onClick = { track?.let(onLyrics) }, enabled = track != null) { Icon(CaolisIcons.LibraryMusic, null); Spacer(Modifier.width(8.dp)); Text(text.lyricsButton) }
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(22.dp)) {
                IconButton(onClick = onPrevious) { Icon(CaolisIcons.SkipPrevious, text.back, tint = Muted, modifier = Modifier.size(32.dp)) }
                Button(onClick = onToggle, modifier = Modifier.size(68.dp), shape = CircleShape, colors = ButtonDefaults.buttonColors(containerColor = Lime, contentColor = Ink)) { Icon(if (playing) CaolisIcons.Pause else Icons.Rounded.PlayArrow, text.play, modifier = Modifier.size(34.dp)) }
                IconButton(onClick = onNext) { Icon(CaolisIcons.SkipNext, text.play, tint = Muted, modifier = Modifier.size(32.dp)) }
            }
            SeekControl(positionMs, durationMs, text, onSeek)
        }
        Text("Caolis · ${text.myWave}", color = Muted, fontSize = 12.sp)
    }

}

@Composable
private fun Waveform(modifier: Modifier = Modifier, playing: Boolean = false) {
    var frameTime by remember { mutableLongStateOf(0L) }
    val smoothed = remember { FloatArray(PlaybackWaveform.BAR_COUNT) }
    val lastFrame = remember { longArrayOf(0L) }
    LaunchedEffect(playing) {
        if (playing) {
            var last = 0L
            while (true) withFrameNanos { if (it - last >= 16_000_000L) { frameTime = it; last = it } }
        }
    }
    Canvas(modifier) {
        val frame = frameTime
        val elapsed = if (lastFrame[0] == 0L) 16.0 else ((frame - lastFrame[0]) / 1_000_000.0).coerceIn(1.0, 100.0)
        val smoothing = (1.0 - kotlin.math.exp(-elapsed / 45.0)).toFloat()
        lastFrame[0] = frame
        val levels = PlaybackWaveform.snapshot()
        val count = PlaybackWaveform.BAR_COUNT
        val slot = size.width / count
        val barWidth = slot * .42f
        repeat(count) { index ->
            val target = if (playing && frame > 0L) levels[index].coerceIn(0f, 1f)
                else (0.03f + 0.14f * kotlin.math.abs(kotlin.math.sin(index * 0.26f)))
            smoothed[index] = if (playing) smoothed[index] + (target - smoothed[index]) * smoothing else target
            val amplitude = smoothed[index]
            val height = size.height * (.06f + kotlin.math.sqrt(amplitude) * .9f)
            drawRoundRect(Lime.copy(alpha = .26f + amplitude * .74f), topLeft = androidx.compose.ui.geometry.Offset(index * slot + (slot - barWidth) / 2f, (size.height - height) / 2f), size = androidx.compose.ui.geometry.Size(barWidth, height), cornerRadius = androidx.compose.ui.geometry.CornerRadius(barWidth))
        }
    }
}

@Composable
private fun OnboardingScreen(step: Int, text: Copy, onNext: () -> Unit, onSkip: () -> Unit) {
    Box(
        Modifier.fillMaxSize().background(Ink),
        contentAlignment = Alignment.Center,
    ) {
        Card(
            Modifier.fillMaxSize().animateContentSize(),
            colors = CardDefaults.cardColors(containerColor = Ink),
            shape = RoundedCornerShape(0.dp),
        ) {
            Column(Modifier.fillMaxSize().padding(horizontal = 24.dp, vertical = 32.dp), verticalArrangement = Arrangement.SpaceBetween) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    CaolisMark(Modifier.size(42.dp))
                    Text("Caolis · 0${step + 1} / 03", color = Lime, fontSize = 13.sp, fontWeight = FontWeight.Medium)
                }
                Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
                    Waveform(modifier = Modifier.fillMaxWidth().height(160.dp))
                    AnimatedContent(targetState = step, label = "intro-step") { current ->
                        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            Text(text.introTitles[current], style = MaterialTheme.typography.headlineLarge, fontWeight = FontWeight.SemiBold)
                            Text(text.introBodies[current], color = Muted, style = MaterialTheme.typography.bodyLarge)
                        }
                    }
                    androidx.compose.material3.LinearProgressIndicator(progress = { (step + 1) / 3f }, modifier = Modifier.fillMaxWidth(), color = Lime, trackColor = SurfaceTwo)
                }
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                    OutlinedButton(onClick = onSkip) { Text(text.skipIntro) }
                    Button(onClick = onNext, colors = ButtonDefaults.buttonColors(containerColor = Lime, contentColor = Ink)) {
                        Text(if (step == 2) text.finishIntro else text.nextIntro)
                        Spacer(Modifier.width(6.dp))
                        Icon(Icons.Rounded.PlayArrow, null)
                    }
                }
            }
        }
    }
}

@Composable
private fun HomeScreen(
    padding: PaddingValues,
    tracks: List<Track>,
    recommendations: List<Track>,
    text: Copy,
    scanning: Boolean,
    onPickFolder: () -> Unit,
    onPlay: (Track) -> Unit,
    onLike: (Track) -> Unit,
) {
    LazyColumn(
        modifier = Modifier.fillMaxSize().padding(padding),
        contentPadding = PaddingValues(start = 18.dp, end = 18.dp, top = 18.dp, bottom = 20.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        item {
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(text.homeTitle, style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.SemiBold)
            }
        }
        item {
            Card(
                colors = CardDefaults.cardColors(containerColor = SurfaceTwo),
                shape = RoundedCornerShape(28.dp),
            ) {
                Box(
                    Modifier.fillMaxWidth()
                        .background(HeroSurface)
                        .padding(22.dp),
                ) {
                    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                            Icon(CaolisIcons.Audiotrack, null, tint = Lime, modifier = Modifier.size(16.dp))
                            Text(text.noAccount, color = Lime, fontWeight = FontWeight.Medium, fontSize = 13.sp)
                        }
                        Text(text.heroTitle, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.SemiBold)
                        Text(text.heroBody, color = Muted, style = MaterialTheme.typography.bodyMedium)
                        Button(onClick = onPickFolder, colors = ButtonDefaults.buttonColors(containerColor = Lime, contentColor = Ink)) {
                            Icon(Icons.Rounded.Add, null)
                            Spacer(Modifier.width(8.dp))
                            Text(if (scanning) text.scanning else text.addMusic, fontWeight = FontWeight.Bold)
                        }
                    }
                }
            }
        }
        if (tracks.isEmpty()) {
            item {
                EmptyLibraryCard(text, scanning)
            }
        } else {
            item { SectionTitle(text.recent, text.localCollection) }
            items(tracks.take(6), key = { it.id }) { track -> TrackLine(track, text, onPlay) { onLike(track) } }
            if (recommendations.isNotEmpty()) item { SectionTitle(text.forYou, text.recommendationHint) }
            items(recommendations.take(5), key = { "rec-${it.id}" }) { track -> TrackLine(track, text, onPlay) { onLike(track) } }
        }
    }
}

@Composable
private fun TrackScreen(
    padding: PaddingValues,
    text: Copy,
    title: String,
    tracks: List<Track>,
    emptyMessage: String,
    actionLabel: String,
    onPickFolder: () -> Unit,
    showFolderAction: Boolean,
    onPlay: (Track) -> Unit,
    onLike: (Track) -> Unit,
    searching: Boolean,
    onRetry: (() -> Unit)? = null,
) {
    LazyColumn(
        modifier = Modifier.fillMaxSize().padding(padding),
        contentPadding = PaddingValues(18.dp),
        verticalArrangement = Arrangement.spacedBy(9.dp),
    ) {
        item { Text(title, style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold) }
        if (searching) item { Text("…", color = Lime, modifier = Modifier.padding(vertical = 18.dp)) }
        if (tracks.isEmpty() && !searching) {
            item {
                Card(colors = CardDefaults.cardColors(containerColor = SurfaceOne), shape = RoundedCornerShape(22.dp)) {
                    Column(Modifier.fillMaxWidth().padding(24.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(12.dp)) {
                        Icon(CaolisIcons.LibraryMusic, null, tint = Lime, modifier = Modifier.size(34.dp))
                        Text(emptyMessage, color = Muted)
                        if (showFolderAction) OutlinedButton(onClick = onPickFolder) { Text(actionLabel) }
                        if (!showFolderAction && onRetry != null) OutlinedButton(onClick = onRetry) { Text(text.retrySearch) }
                    }
                }
            }
        }
        items(tracks, key = { it.id }) { track -> TrackLine(track, text, onPlay) { onLike(track) } }
    }
}

@Composable
private fun EmptyLibraryCard(text: Copy, scanning: Boolean) {
    Card(colors = CardDefaults.cardColors(containerColor = Color(0x00181C14)), shape = RoundedCornerShape(22.dp)) {
        Row(Modifier.fillMaxWidth().padding(16.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            Surface(shape = RoundedCornerShape(14.dp), color = Color(0x1FC9F276), modifier = Modifier.size(46.dp)) {
                Box(contentAlignment = Alignment.Center) { Icon(CaolisIcons.LibraryMusic, null, tint = Lime) }
            }
            Column {
                Text(if (scanning) text.scanning else text.emptyLibrary, fontWeight = FontWeight.SemiBold)
                Text(text.emptyLibraryBody, color = Muted, style = MaterialTheme.typography.bodySmall)
            }
        }
    }
}

@Composable
private fun SectionTitle(title: String, subtitle: String) {
    Column(Modifier.padding(top = 3.dp, bottom = 2.dp)) {
        Text(title, style = MaterialTheme.typography.titleLarge, fontWeight = FontWeight.SemiBold)
        Text(subtitle, style = MaterialTheme.typography.bodySmall, color = Muted)
    }
}

@Composable
private fun TrackLine(track: Track, text: Copy, onPlay: (Track) -> Unit, onExplain: (() -> Unit)? = null, onLike: () -> Unit) {
    val context = LocalContext.current
    val feedback = LocalFeedback.current
    val onLyrics = LocalLyricsClick.current
    Card(
        modifier = Modifier.fillMaxWidth().clickable {
            if (track.mediaUri.isNotBlank()) onPlay(track)
            else track.pageUri?.let { openExternal(context, it) }
        },
        colors = CardDefaults.cardColors(containerColor = SurfaceOne),
        shape = RoundedCornerShape(18.dp),
    ) {
        Row(Modifier.padding(10.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            TrackArtwork(track, Modifier.size(52.dp))
            Column(Modifier.weight(1f)) {
                Text(track.displayTitle, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                if (track.artistNames.isEmpty()) Text(text.unknownArtist, color = Muted, style = MaterialTheme.typography.bodySmall)
                else ArtistLinks(track)
                if (track.preview) Text(if (SettingsStore(context).language == "ru") "Превью · ${track.source}" else "Preview · ${track.source}", color = Muted, fontSize = 11.sp)
                else if (track.mediaUri.isBlank()) Text(track.source, color = Muted, fontSize = 10.sp, maxLines = 1)
                if (track.licenseUri != null) {
                    Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                        track.pageUri?.let { uri ->
                            Text(track.source, color = Lime, fontSize = 10.sp, modifier = Modifier.clickable { openExternal(context, uri) })
                        }
                        Text(text.license, color = Muted, fontSize = 10.sp, modifier = Modifier.clickable { openExternal(context, track.licenseUri) })
                    }
                }
                if (onExplain != null) TextButton(onClick = onExplain, contentPadding = PaddingValues(0.dp)) {
                    Text(if (SettingsStore(context).language == "ru") "Почему этот трек?" else "Why this track?", color = Lime, fontSize = 12.sp)
                }
            }
            IconButton(onClick = onLike) { Icon(if (track.liked) Icons.Rounded.Favorite else Icons.Rounded.FavoriteBorder, text.like, tint = if (track.liked) Lime else Muted) }
            if (feedback != null) {
                val disliked = track.id in feedback.first
                IconButton(onClick = { feedback.second(track) }) {
                    Icon(CaolisIcons.ThumbDown, if (SettingsStore(context).language == "ru") "Дизлайк" else "Dislike",
                        tint = if (disliked) Lime else Muted)
                }
            }
            IconButton(onClick = { onLyrics(track) }, modifier = Modifier.size(36.dp)) {
                Icon(CaolisIcons.LibraryMusic, text.lyricsButton, tint = Muted)
            }
            if (track.mediaUri.isBlank()) Icon(CaolisIcons.OpenInNew, text.openSource, tint = Lime)
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun ArtistLinks(track: Track) {
    val onArtist = LocalArtistClick.current
    FlowRow(horizontalArrangement = Arrangement.spacedBy(5.dp)) {
        track.artistNames.forEachIndexed { index, name ->
            if (index > 0) Text("·", color = Muted, style = MaterialTheme.typography.bodySmall)
            Text(
                name, color = Muted, style = MaterialTheme.typography.bodySmall,
                modifier = Modifier.clickable { onArtist(name) }.padding(vertical = 2.dp),
            )
        }
    }
}

private fun openExternal(context: android.content.Context, uri: Uri) {
    if (uri.scheme != "https" && uri.scheme != "http") return
    runCatching { context.startActivity(android.content.Intent(android.content.Intent.ACTION_VIEW, uri)) }
        .onFailure { Toast.makeText(context, copy(SettingsStore(context).language).openLinkFailed, Toast.LENGTH_SHORT).show() }
}

@Composable
private fun ArtistScreen(
    padding: PaddingValues, name: String, info: ArtistInfo?, tracks: List<Track>, loading: Boolean,
    text: Copy, rating: Int, onRate: (Int) -> Unit, onPlay: (Track) -> Unit, onLike: (Track) -> Unit,
) {
    val context = LocalContext.current
    val ru = SettingsStore(context).language == "ru"
    var expanded by remember(name) { mutableStateOf(false) }
    var summaryTruncated by remember(info?.summary) { mutableStateOf(false) }
    val artwork = info?.artworkUrl?.takeIf { it.isNotBlank() }
    var artworkFailed by remember(artwork) { mutableStateOf(false) }
    LazyColumn(
        Modifier.fillMaxSize().padding(padding), contentPadding = PaddingValues(18.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        item {
            Card(colors = CardDefaults.cardColors(containerColor = SurfaceTwo.copy(alpha = .92f)), shape = RoundedCornerShape(24.dp)) {
                Column(Modifier.fillMaxWidth().padding(20.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(16.dp),
                    ) {
                        if (artwork != null && !artworkFailed) {
                            AsyncImage(
                                model = artwork,
                                contentDescription = null,
                                modifier = Modifier.size(72.dp).clip(CircleShape),
                                onError = { artworkFailed = true },
                                contentScale = ContentScale.Crop,
                            )
                        }
                        Text(name, style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold)
                    }
                    if (info != null) {
                        if (info.summary.isNotBlank()) {
                            Text(
                                info.summary, color = Muted, maxLines = if (expanded) Int.MAX_VALUE else 5,
                                overflow = TextOverflow.Ellipsis,
                                onTextLayout = { if (!expanded) summaryTruncated = it.hasVisualOverflow },
                            )
                            if (summaryTruncated) {
                                TextButton(onClick = { expanded = !expanded }) { Text(if (expanded) (if (ru) "Свернуть" else "Show less") else (if (ru) "Подробнее" else "Show more")) }
                            }
                        } else Text(if (ru) "Описание недоступно" else "Biography unavailable", color = Muted)
                        if (info.pageUrl.startsWith("https://")) TextButton(onClick = { openExternal(context, Uri.parse(info.pageUrl)) }) {
                            Icon(CaolisIcons.OpenInNew, null); Spacer(Modifier.width(6.dp)); Text(if (info.source == "Wikipedia") text.openArticle else info.source)
                        }
                    } else if (loading) Text("…", color = Muted)
                    else Text(text.artistUnavailable, color = Muted)
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        val likedLabel = if (ru) "Лайк исполнителю" else "Like artist"
                        val dislikedLabel = if (ru) "Дизлайк исполнителю" else "Dislike artist"
                        TextButton(onClick = { onRate(1) }) {
                            Icon(if (rating == 1) Icons.Rounded.Favorite else Icons.Rounded.FavoriteBorder, null, tint = if (rating == 1) Lime else Muted)
                            Spacer(Modifier.width(6.dp)); Text(likedLabel)
                        }
                        TextButton(onClick = { onRate(-1) }) {
                            Icon(CaolisIcons.ThumbDown, null, tint = if (rating == -1) Lime else Muted)
                            Spacer(Modifier.width(6.dp)); Text(dislikedLabel)
                        }
                    }
                }
            }
        }
        item { SectionTitle(text.artistTracks, if (loading) "…" else "${tracks.size}") }
        items(tracks, key = { it.id }) { track -> TrackLine(track, text, onPlay) { onLike(track) } }
    }
}

@Composable
private fun TrackArtwork(track: Track, modifier: Modifier = Modifier) {
    val remoteArtwork by produceState<String?>(null, track.artworkUri, track.title, track.artist, track.album) {
        value = null
        value = if (track.artworkUri == null) ArtworkRepository.find(track.title, track.artist, track.album) else null
    }
    val artwork: Any? = track.artworkUri ?: remoteArtwork
    val shape = RoundedCornerShape(13.dp)
    Box(modifier.clip(shape).background(Color(0xFF293021)), contentAlignment = Alignment.Center) {
        Icon(CaolisIcons.Album, null, tint = Lime, modifier = Modifier.size(25.dp))
        if (artwork != null) {
            AsyncImage(
                model = artwork,
                contentDescription = null,
                modifier = Modifier.fillMaxSize(),
                contentScale = ContentScale.Crop,
            )
        }
    }
}

@Composable
private fun PlayerDock(track: Track, playing: Boolean, position: LongState, duration: LongState, onSeek: (Long) -> Unit, onPrevious: () -> Unit, onToggle: () -> Unit, onNext: () -> Unit, onOpen: () -> Unit) {
    val ru = SettingsStore(LocalContext.current).language == "ru"
    Card(
        Modifier.fillMaxWidth().padding(horizontal = 10.dp, vertical = 5.dp),
        shape = RoundedCornerShape(20.dp),
        colors = CardDefaults.cardColors(containerColor = Color(0xFF22281B).copy(alpha = .78f)),
    ) {
        Row(Modifier.fillMaxWidth().clickable(onClick = onOpen).padding(horizontal = 10.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(9.dp)) {
            AnimatedContent(
                targetState = track, contentKey = { it.id }, modifier = Modifier.size(44.dp),
                transitionSpec = { fadeIn(tween(180)) togetherWith fadeOut(tween(120)) },
                label = "dock-artwork",
            ) { current -> TrackArtwork(current, Modifier.fillMaxSize()) }
            Column(Modifier.weight(1f)) {
                Text(track.displayTitle, maxLines = 1, overflow = TextOverflow.Ellipsis, fontSize = 12.sp, fontWeight = FontWeight.SemiBold)
                Text(if (track.preview) "${track.artist} · ${if (ru) "Превью" else "Preview"}" else track.artist, maxLines = 1, overflow = TextOverflow.Ellipsis, fontSize = 10.sp, color = Muted)
            }
            IconButton(onClick = onPrevious) { Icon(CaolisIcons.SkipPrevious, null, tint = Muted) }
            IconButton(onClick = onToggle) { Icon(if (playing) CaolisIcons.Pause else Icons.Rounded.PlayArrow, null, tint = Lime) }
            IconButton(onClick = onNext) { Icon(CaolisIcons.SkipNext, null, tint = Muted) }
        }
        SeekControl(position.longValue, duration.longValue, null, onSeek, Modifier.padding(horizontal = 10.dp))
    }
}

@Composable
private fun SeekControl(positionMs: Long, durationMs: Long, text: Copy?, onSeek: (Long) -> Unit, modifier: Modifier = Modifier) {
    val duration = durationMs.coerceAtLeast(0L)
    val position = positionMs.coerceIn(0L, duration.coerceAtLeast(1L))
    var dragging by remember(duration) { mutableStateOf<Float?>(null) }
    Column(modifier) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
            Text(formatTime(dragging?.toLong() ?: position), color = Muted, fontSize = 10.sp)
            Text(formatTime(duration), color = Muted, fontSize = 10.sp)
        }
        Slider(
            value = dragging ?: position.toFloat(), onValueChange = { dragging = it },
            onValueChangeFinished = { dragging?.let { onSeek(it.toLong()) }; dragging = null },
            valueRange = 0f..duration.coerceAtLeast(1L).toFloat(), enabled = duration > 0L,
        )
    }
}

private fun formatTime(valueMs: Long): String {
    val totalSeconds = (valueMs / 1000).coerceAtLeast(0)
    return "%d:%02d".format(totalSeconds / 60, totalSeconds % 60)
}

@Composable
private fun SettingsScreen(
    padding: PaddingValues,
    language: String,
    theme: String,
    autoplay: Boolean,
    text: Copy,
    scanning: Boolean,
    hasFolder: Boolean,
    audioOutputs: List<AudioOutput>,
    selectedAudioOutput: String,
    audioFeatureSamples: Int,
    audioFeatureCount: Int,
    languageStats: String,
    onSelectAudioOutput: (String) -> Unit,
    onLanguage: (String) -> Unit,
    onTheme: (String) -> Unit,
    onAutoplay: (Boolean) -> Unit,
    onPickFolder: () -> Unit,
    onShowChangelog: () -> Unit,
    onShowUpdates: () -> Unit,
) {
    LazyColumn(Modifier.fillMaxSize().padding(padding), contentPadding = PaddingValues(18.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        item { Text(text.settings, style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold) }
        item {
            SettingsCard("Caolis ${com.caolis.core.Core.currentVersion()}", if (language == "ru") "Версия приложения" else "App version") {
                OutlinedButton(onClick = onShowChangelog) { Text(if (language == "ru") "Что нового" else "What's new") }
                OutlinedButton(onClick = onShowUpdates) { Text(if (language == "ru") "Проверить обновления" else "Check for updates") }
            }
        }
        item {
            SettingsCard(text.appearance, text.appearanceBody) {
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    OutlinedButton(onClick = { onLanguage("en") }, modifier = Modifier.weight(1f)) { Text("English", color = if (language == "en") Lime else Muted) }
                    OutlinedButton(onClick = { onLanguage("ru") }, modifier = Modifier.weight(1f)) { Text("Русский", color = if (language == "ru") Lime else Muted) }
                }
                ThemePicker(theme, text, onTheme)
            }
        }
        item {
            SettingsCard(text.audioOutputTitle, text.audioOutputHelp) {
                AudioOutputPicker(audioOutputs, selectedAudioOutput, text.systemOutput, onSelectAudioOutput)
            }
        }
        item {
            SettingsCard(text.folders, text.foldersBody) {
                SettingHint(CaolisIcons.FolderOpen, if (scanning) text.scanning else if (hasFolder) text.folderSelected else text.emptyLibrary)
                Button(onClick = onPickFolder, colors = ButtonDefaults.buttonColors(containerColor = Lime, contentColor = Ink)) {
                    Icon(Icons.Rounded.Add, null); Spacer(Modifier.width(6.dp)); Text(text.addMusic)
                }
            }
        }
        item {
            SettingsCard(text.recommendations, text.recommendationHint) {
                SettingHint(CaolisIcons.Language, languageStats.ifBlank { text.languageStats })
                SettingHint(CaolisIcons.Tune, if (audioFeatureCount >= AudioFeatureAnalyzer.FEATURE_COUNT) text.profileLearned.format(audioFeatureCount, audioFeatureSamples) else text.profileLearning)
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
                    Text(text.autoplay, modifier = Modifier.weight(1f))
                    Switch(checked = autoplay, onCheckedChange = onAutoplay)
                }
            }
        }
    }
}

@Composable
private fun ThemePicker(theme: String, text: Copy, onSelect: (String) -> Unit) {
    var expanded by remember { mutableStateOf(false) }
    val options = listOf(
        "dark-lime" to text.darkLime,
        "dark-ocean" to text.darkOcean,
        "dark-violet" to text.darkViolet,
        "dark-amber" to text.darkAmber,
    )
    Box {
        OutlinedButton(onClick = { expanded = true }, modifier = Modifier.fillMaxWidth()) {
            Icon(CaolisIcons.Tune, null, tint = Lime)
            Spacer(Modifier.width(8.dp))
            Text(options.firstOrNull { it.first == theme }?.second ?: text.darkLime, modifier = Modifier.weight(1f), textAlign = androidx.compose.ui.text.style.TextAlign.Start)
        }
        DropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
            options.forEach { (value, label) ->
                DropdownMenuItem(text = { Text(label) }, onClick = { expanded = false; onSelect(value) })
            }
        }
    }
}

@Composable
private fun AudioOutputPicker(
    outputs: List<AudioOutput>,
    selectedKey: String,
    systemOutput: String,
    onSelect: (String) -> Unit,
) {
    var expanded by remember { mutableStateOf(false) }
    val automatic = if (SettingsStore(LocalContext.current).language == "ru") "Автоматически" else "Automatic"
    val selected = when (selectedKey) {
        "" -> automatic
        AudioRoutePolicy.SYSTEM -> systemOutput
        else -> outputs.firstOrNull { it.key == selectedKey }?.label ?: automatic
    }
    Box {
        OutlinedButton(onClick = { expanded = true }, modifier = Modifier.fillMaxWidth()) {
            Icon(CaolisIcons.Audiotrack, null, tint = Lime)
            Spacer(Modifier.width(8.dp))
            Text(selected, modifier = Modifier.weight(1f), maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        DropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
            DropdownMenuItem(text = { Text(automatic) }, onClick = { expanded = false; onSelect("") })
            DropdownMenuItem(text = { Text(systemOutput) }, onClick = { expanded = false; onSelect(AudioRoutePolicy.SYSTEM) })
            outputs.forEach { output ->
                DropdownMenuItem(
                    text = { Text(output.label, maxLines = 1, overflow = TextOverflow.Ellipsis) },
                    onClick = { expanded = false; onSelect(output.key) },
                )
            }
        }
    }
}

@Composable
private fun SettingsCard(title: String, subtitle: String, content: @Composable ColumnScope.() -> Unit) {
    Card(colors = CardDefaults.cardColors(containerColor = SurfaceOne), shape = RoundedCornerShape(22.dp)) {
        Column(Modifier.fillMaxWidth().padding(18.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
                Text(title, fontWeight = FontWeight.Bold)
                Text(subtitle, style = MaterialTheme.typography.bodySmall, color = Muted)
            }
            content()
        }
    }
}

@Composable
private fun SettingHint(icon: androidx.compose.ui.graphics.vector.ImageVector, label: String) {
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Icon(icon, null, tint = Lime, modifier = Modifier.size(20.dp))
        Text(label, color = Muted, style = MaterialTheme.typography.bodyMedium)
    }
}

@Composable
private fun ProfileScreen(
    padding: PaddingValues,
    text: Copy,
    profileName: String,
    months: List<MonthSummary>,
    language: String,
    profilePayload: String,
    onSaveProfile: (String) -> Unit,
    onScanProfile: () -> Unit,
) {
    var name by remember { mutableStateOf(profileName) }
    var showQr by remember { mutableStateOf(false) }
    var saved by remember { mutableStateOf(false) }
    LaunchedEffect(profileName) { name = profileName }
    Column(Modifier.fillMaxSize().padding(padding).verticalScroll(rememberScrollState()).padding(20.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Text(text.profile, style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold)
        Card(colors = CardDefaults.cardColors(containerColor = SurfaceOne), shape = RoundedCornerShape(24.dp)) {
            Column(Modifier.fillMaxWidth().padding(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Icon(Icons.Rounded.AccountCircle, null, tint = Lime, modifier = Modifier.size(52.dp))
                Text(text.localProfile, fontWeight = FontWeight.Bold, style = MaterialTheme.typography.titleLarge)
                Text(text.localProfileBody, color = Muted)
                OutlinedTextField(value = name, onValueChange = { name = it.limitProfileName(); saved = false }, label = { Text(text.profileNameField) }, singleLine = true, modifier = Modifier.fillMaxWidth())
                Button(onClick = { onSaveProfile(name); saved = true }, enabled = name.isNotBlank(), colors = ButtonDefaults.buttonColors(containerColor = Lime, contentColor = Ink)) { Text(text.signIn) }
                if (saved) Text(text.profileSaved, color = Lime, style = MaterialTheme.typography.bodySmall)
                OutlinedButton(onClick = onScanProfile, modifier = Modifier.fillMaxWidth()) { Icon(CaolisIcons.Language, null); Spacer(Modifier.width(8.dp)); Text(text.scanQr) }
                if (profileName.isNotBlank()) {
                    OutlinedButton(onClick = { showQr = true }, modifier = Modifier.fillMaxWidth()) { Icon(CaolisIcons.LibraryMusic, null); Spacer(Modifier.width(8.dp)); Text(text.showProfileQr) }
                } else {
                    Text(text.profileQrHelp, color = Muted, style = MaterialTheme.typography.bodySmall)
                }
                Text(text.profileQrHelp, color = Muted, style = MaterialTheme.typography.bodySmall)
            }
        }
        Card(colors = CardDefaults.cardColors(containerColor = SurfaceOne), shape = RoundedCornerShape(24.dp)) {
            Column(Modifier.fillMaxWidth().padding(20.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text(if (language == "ru") "Статистика прослушиваний" else "Listening statistics", fontWeight = FontWeight.Bold, style = MaterialTheme.typography.titleLarge)
                if (months.isEmpty()) Text(if (language == "ru") "Статистика появится после прослушивания" else "Statistics will appear after listening", color = Muted)
                for (month in months) {
                    Text("${month.month} · ${if (language == "ru") "Прослушивания" else "Plays"}: ${month.plays} · ${if (language == "ru") "Треки" else "Tracks"}: ${month.tracks}", fontWeight = FontWeight.SemiBold)
                    fun top(counts: Map<String, Int>) = counts.entries.sortedWith(compareByDescending<Map.Entry<String, Int>> { it.value }.thenBy { it.key }).take(3).joinToString(" · ") { "${it.key} (${it.value})" }
                    if (month.artists.isNotEmpty()) Text("${if (language == "ru") "Исполнители" else "Artists"} · ${top(month.artists)}", color = Muted)
                    if (month.languages.isNotEmpty()) Text("${if (language == "ru") "Языки" else "Languages"} · ${top(month.languages)}", color = Muted)
                }
            }
        }
    }
    if (showQr) {
        val qrDisplay by produceState<Result<Pair<Bitmap, String>>?>(null, profilePayload) {
            value = withContext(Dispatchers.Default) {
                runCatching {
                    val encrypted = ProfileTransferCodec.encryptPayload(profilePayload)
                    val matrix = MultiFormatWriter().encode(encrypted.payload, BarcodeFormat.QR_CODE, 600, 600)
                    val pixels = IntArray(600 * 600) { index ->
                        if (matrix[index % 600, index / 600]) android.graphics.Color.BLACK else android.graphics.Color.WHITE
                    }
                    Bitmap.createBitmap(pixels, 600, 600, Bitmap.Config.ARGB_8888) to encrypted.code
                }
            }
        }
        val result = qrDisplay
        val display = result?.getOrNull()
        if (display == null) {
            AlertDialog(
                onDismissRequest = { showQr = false },
                containerColor = SurfaceTwo,
                title = { Text(text.showProfileQr) },
                text = {
                    Text(
                        if (result == null) text.profileQrHelp
                        else if (language == "ru") "Не удалось создать QR-код." else "Could not create the QR code.",
                        color = Muted,
                    )
                },
                confirmButton = { TextButton(onClick = { showQr = false }) { Text(text.back) } },
            )
        } else {
            AlertDialog(
                onDismissRequest = { showQr = false },
                containerColor = SurfaceTwo,
                title = { Text(text.showProfileQr) },
                text = {
                    Column(
                        Modifier.verticalScroll(rememberScrollState()),
                        horizontalAlignment = Alignment.CenterHorizontally,
                        verticalArrangement = Arrangement.spacedBy(8.dp),
                    ) {
                        Image(display.first.asImageBitmap(), text.showProfileQr, Modifier.fillMaxWidth().aspectRatio(1f))
                        Text(text.profileQrHelp, color = Muted)
                        Text("${text.accessCode}: ${display.second}", fontWeight = FontWeight.Bold, color = Lime)
                    }
                },
                confirmButton = { Button(onClick = { showQr = false }) { Text(text.back) } },
            )
        }
    }
}

private fun profilePayload(name: String, tracks: List<Track>, store: SettingsStore, history: ListeningCounts): String {
    val (likedArtists, likedGenres) = RecommendationEngine.likedPreferences(tracks, store.likedIds(), store.likedCredits())
    return ProfileTransferCodec.encode(
        ProfileTransfer(
            profileName = name,
            preferredArtists = store.preferredArtists() + likedArtists,
            preferredGenres = store.preferredGenres() + likedGenres,
            artistPlays = mergeCounts(store.artistPlays(), history.artists),
            genrePlays = mergeCounts(store.genrePlays(), history.genres),
            languagePlays = mergeCounts(store.languagePlays(), history.languages),
            audioFeatures = store.audioProfile(),
            artistRatings = store.artistRatings(),
        ),
    )
}

@Composable
private fun CaolisMark(modifier: Modifier = Modifier) {
    Image(
        painter = painterResource(R.drawable.ic_launcher),
        contentDescription = "Caolis",
        modifier = modifier,
        contentScale = ContentScale.Fit,
    )
}

@Composable
private fun CaolisTheme(theme: String, content: @Composable () -> Unit) {
    val palette = when (theme) {
        "dark-ocean" -> Color(0xFF80D8FF) to Color(0xFF438EAF)
        "dark-violet" -> Color(0xFFD0A6FF) to Color(0xFF946AC5)
        "dark-amber" -> Color(0xFFFFC978) to Color(0xFFBD8541)
        else -> Color(0xFFC9F276) to Color(0xFF8FBD3F)
    }
    SideEffect {
        Lime = palette.first
        DeepLime = palette.second
    }
    val colors = darkColorScheme(
        primary = palette.first,
        onPrimary = Ink,
        secondary = palette.second,
        background = Ink,
        surface = SurfaceOne,
        onSurface = Color(0xFFEDF2E5),
        onBackground = Color(0xFFEDF2E5),
    )
    MaterialTheme(colorScheme = colors, content = content)
}

internal data class Copy(
    val tagline: String, val greeting: String, val home: String, val library: String, val online: String, val forYou: String, val myWave: String, val waveHint: String, val playWave: String, val nowPlaying: String,
    val settings: String, val profile: String, val back: String, val searchLibrary: String, val searchOnline: String,
    val homeTitle: String, val heroTitle: String, val heroBody: String, val noAccount: String, val addMusic: String,
    val emptyLibrary: String, val emptyLibraryBody: String, val localCollection: String, val recent: String,
    val recommendationHint: String, val noRecommendations: String, val searchOpenAudio: String, val noOnlineResults: String, val searchFailed: String, val retrySearch: String,
    val scanning: String, val unknownArtist: String, val like: String, val play: String, val appearance: String,
    val appearanceBody: String, val darkLime: String, val darkOcean: String, val darkViolet: String, val darkAmber: String, val folders: String, val foldersBody: String,
    val folderSelected: String, val recommendations: String, val languageStats: String, val profileLearning: String, val profileLearned: String, val autoplay: String, val localProfile: String,
    val localProfileBody: String, val signIn: String, val scanQr: String, val authNotConnected: String,
    val audioOutputTitle: String, val audioOutputHelp: String, val systemOutput: String,
    val introTitles: List<String>, val introBodies: List<String>, val skipIntro: String, val nextIntro: String, val finishIntro: String,
    val profileNameField: String, val showProfileQr: String, val profileQrHelp: String, val profileSaved: String, val accessCode: String,
    val lyricsButton: String, val lyricsLoading: String, val lyricsUnavailable: String,
    val openSource: String, val openArticle: String, val artistUnavailable: String, val artistTracks: String,
    val license: String, val openLinkFailed: String,
)

private fun copy(language: String) = if (language == "ru") Copy(
    tagline = "Личная музыка", greeting = "Твоя музыка", home = "Главная", library = "Медиатека",
    online = "Онлайн", forYou = "Для тебя", myWave = "Моя волна", waveHint = "Микс по твоим прослушиваниям", playWave = "Запустить мою волну", nowPlaying = "Сейчас играет", settings = "Настройки", profile = "Профиль", back = "Назад",
    searchLibrary = "Поиск в медиатеке", searchOnline = "Поиск открытой музыки", homeTitle = "Твоя музыка",
    heroTitle = "Твоя медиатека", heroBody = "Выбери папку с треками, чтобы добавить их в медиатеку.",
    noAccount = "Без аккаунта", addMusic = "Добавить музыку", emptyLibrary = "Медиатека пока пуста",
    emptyLibraryBody = "Добавь папку, чтобы найти локальные треки.", localCollection = "Твоя коллекция", recent = "Недавно добавлено",
    recommendationHint = "Подборка учитывает твои прослушивания", noRecommendations = "Добавь музыку, чтобы получить рекомендации",
    searchOpenAudio = "Ищи полные треки с лицензией Creative Commons", noOnlineResults = "Открытые треки не найдены", searchFailed = "Поиск не выполнился. Проверь подключение и повтори.", retrySearch = "Повторить",
    scanning = "Сканирование…", unknownArtist = "Неизвестный исполнитель", like = "Нравится", play = "Воспроизвести",
    appearance = "Оформление", appearanceBody = "Язык интерфейса и цветовая тема.", darkLime = "Тёмный лайм", darkOcean = "Синий океан", darkViolet = "Мягкий фиолетовый", darkAmber = "Тёплый янтарный",
    folders = "Музыкальные папки", foldersBody = "Выбери папку с музыкой на устройстве.", folderSelected = "Папка подключена",
    recommendations = "Рекомендации", languageStats = "Языковые предпочтения появятся по мере прослушивания.", profileLearning = "Слушай музыку: Caolis постепенно соберёт звуковой профиль из 128 параметров.", profileLearned = "Звуковой профиль: %1\$d параметров · %2\$d анализов треков.", autoplay = "Автоматически включать следующий трек",
    localProfile = "Локальный профиль", localProfileBody = "Пока профиль хранится только на этом устройстве.",
    signIn = "Создать локальный профиль", scanQr = "Сканировать QR профиля", authNotConnected = "",
    audioOutputTitle = "Аудиовыход", audioOutputHelp = "Выбери динамик или наушники для музыки.", systemOutput = "По умолчанию системы",
    introTitles = listOf("Музыка на твоих условиях", "Музыка под твой вкус", "Всё нужное рядом"),
    introBodies = listOf("Добавь папку с музыкой. Caolis просканирует её в фоне.", "Ставь лайки и слушай треки: рекомендации учитывают твои предпочтения прямо на устройстве.", "Управляй очередью, аудиовыходом и фоновым воспроизведением в настройках."),
    skipIntro = "Пропустить", nextIntro = "Далее", finishIntro = "Начать слушать",
    profileNameField = "Имя профиля", showProfileQr = "Показать QR профиля", profileQrHelp = "Сканируй этот QR на новом устройстве и введи одноразовый код с этого экрана.", profileSaved = "Профиль сохранён на устройстве.", accessCode = "Код доступа",
    lyricsButton = "Текст песни", lyricsLoading = "Загружаю текст…", lyricsUnavailable = "Текст для этого трека не найден.",
    openSource = "Открыть в каталоге", openArticle = "Читать в Википедии", artistUnavailable = "Справка об исполнителе не найдена.", artistTracks = "Треки исполнителя",
    license = "Лицензия", openLinkFailed = "Не удалось открыть ссылку",
) else Copy(
    tagline = "Personal audio", greeting = "Your music", home = "Home", library = "Library", online = "Online",
    forYou = "For you", myWave = "My Wave", waveHint = "A mix based on your listening", playWave = "Play My Wave", nowPlaying = "Now playing", settings = "Settings", profile = "Profile", back = "Back", searchLibrary = "Search your library",
    searchOnline = "Search open music", homeTitle = "Your music", heroTitle = "Your library",
    heroBody = "Choose a folder of tracks to add them to your library.",
    noAccount = "No account required", addMusic = "Add your music", emptyLibrary = "Your library is empty",
    emptyLibraryBody = "Choose a folder to find local tracks.", localCollection = "Your collection", recent = "Recently added",
    recommendationHint = "Suggestions shaped by your listening", noRecommendations = "Add music to start getting recommendations",
    searchOpenAudio = "Find full tracks shared under Creative Commons licences", noOnlineResults = "No open tracks found", searchFailed = "Search failed. Check your connection and try again.", retrySearch = "Try again",
    scanning = "Scanning…", unknownArtist = "Unknown artist", like = "Like", play = "Play",
    appearance = "Appearance", appearanceBody = "Interface language and colour theme.", darkLime = "Dark lime", darkOcean = "Ocean blue", darkViolet = "Soft violet", darkAmber = "Warm amber",
    folders = "Music folders", foldersBody = "Choose a folder with music on this device.", folderSelected = "Folder connected",
    recommendations = "Recommendations", languageStats = "Language preferences appear as you listen.", profileLearning = "Play music to build a local sound profile from 128 audio features.", profileLearned = "Sound profile: %1\$d features · %2\$d track analyses.", autoplay = "Play the next track automatically",
    localProfile = "Local profile", localProfileBody = "Your profile is stored only on this device for now.",
    signIn = "Create local profile", scanQr = "Scan profile QR", authNotConnected = "",
    audioOutputTitle = "Audio output", audioOutputHelp = "Choose the speaker or headphones for music.", systemOutput = "System default",
    introTitles = listOf("Music on your terms", "A soundtrack that fits you", "Everything within reach"),
    introBodies = listOf("Choose a music folder. Caolis scans it in the background.", "Like and play tracks. Recommendations learn locally from your choices.", "Control the queue, audio output and background playback in settings."),
    skipIntro = "Skip", nextIntro = "Next", finishIntro = "Start listening",
    profileNameField = "Profile name", showProfileQr = "Show profile QR", profileQrHelp = "Scan this QR on the new device, then enter the one-time code shown here.", profileSaved = "Profile saved on this device.", accessCode = "Access code",
    lyricsButton = "Lyrics", lyricsLoading = "Loading lyrics…", lyricsUnavailable = "No lyrics were found for this track.",
    openSource = "Open in catalog", openArticle = "Read on Wikipedia", artistUnavailable = "No artist summary was found.", artistTracks = "Artist tracks",
    license = "License", openLinkFailed = "Unable to open link",
)
