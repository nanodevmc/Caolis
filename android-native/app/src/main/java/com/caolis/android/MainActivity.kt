package com.caolis.android

import android.content.ComponentName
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
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.animateContentSize
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBars
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.QueueMusic
import androidx.compose.material.icons.rounded.AccountCircle
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Album
import androidx.compose.material.icons.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Audiotrack
import androidx.compose.material.icons.rounded.Favorite
import androidx.compose.material.icons.rounded.FavoriteBorder
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material.icons.rounded.GraphicEq
import androidx.compose.material.icons.rounded.Language
import androidx.compose.material.icons.rounded.LibraryMusic
import androidx.compose.material.icons.rounded.OpenInNew
import androidx.compose.material.icons.rounded.Pause
import androidx.compose.material.icons.rounded.PlayArrow
import androidx.compose.material.icons.rounded.Public
import androidx.compose.material.icons.rounded.Recommend
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material.icons.rounded.SkipNext
import androidx.compose.material.icons.rounded.SkipPrevious
import androidx.compose.material.icons.rounded.Tune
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
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.produceState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.SideEffect
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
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
import com.caolis.android.data.AppLogger
import com.caolis.android.data.LocalAudioRepository
import com.caolis.android.data.LyricsRepository
import com.caolis.android.data.OpenAudioRepository
import com.caolis.android.data.RecommendationEngine
import com.caolis.android.data.SettingsStore
import com.caolis.android.data.Track
import com.caolis.android.data.TrackFeatureStore
import com.caolis.android.data.ProfileTransfer
import com.caolis.android.data.ProfileTransferCodec
import com.caolis.android.playback.PlaybackService
import com.google.zxing.BarcodeFormat
import com.google.zxing.MultiFormatWriter
import com.journeyapps.barcodescanner.ScanContract
import com.journeyapps.barcodescanner.ScanOptions
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.util.concurrent.Executor
import com.caolis.android.playback.PlaybackWaveform

private var Lime by mutableStateOf(Color(0xFFC9F276))
private var DeepLime by mutableStateOf(Color(0xFF8FBD3F))
private val Ink = Color(0xFF10130D)
private val SurfaceOne = Color(0xFF181C14)
private val SurfaceTwo = Color(0xFF20251B)
private val Muted = Color(0xFFA7B09C)

private data class AudioOutput(val id: Int, val key: String, val label: String)

class MainActivity : ComponentActivity() {
    private var theme by mutableStateOf("dark-lime")
    private var mediaController by mutableStateOf<MediaController?>(null)
    private var playing by mutableStateOf(false)
    private var playbackPositionMs by mutableLongStateOf(0L)
    private var playbackDurationMs by mutableLongStateOf(0L)
    private var waveformLevels by mutableStateOf(List(PlaybackWaveform.BAR_COUNT) { 0f })
    private var nowPlaying by mutableStateOf<Track?>(null)
    private var analyzedFeatures by mutableStateOf<Pair<String, List<Float>>?>(null)
    private val analyzingTrackIds = mutableSetOf<String>()
    private val trackFeatureStore by lazy { TrackFeatureStore(this) }
    private var playQueue: List<Track> = emptyList()
    private val audioManager by lazy { getSystemService(AUDIO_SERVICE) as AudioManager }
    private var audioOutputs by mutableStateOf<List<AudioOutput>>(emptyList())
    private var selectedAudioOutput by mutableStateOf("")
    private var profileImportRevision by mutableIntStateOf(0)
    private val profileQrScanner = registerForActivityResult(ScanContract()) { result ->
        val contents = result.contents ?: return@registerForActivityResult
        if (contents.startsWith("caolis-profile:v2:")) {
            val codeInput = EditText(this).apply {
                hint = if (SettingsStore(this@MainActivity).language == "ru") "8-значный код с исходного устройства" else "8-digit code from the source device"
                inputType = InputType.TYPE_CLASS_NUMBER or InputType.TYPE_NUMBER_VARIATION_PASSWORD
                filters = arrayOf(android.text.InputFilter.LengthFilter(8))
            }
            android.app.AlertDialog.Builder(this)
                .setTitle(if (SettingsStore(this).language == "ru") "Зашифрованный профиль" else "Encrypted profile")
                .setMessage(if (SettingsStore(this).language == "ru") "Введи 8-значный одноразовый код, показанный рядом с QR-кодом." else "Enter the 8-digit one-time code shown beside the QR code.")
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
                if (position != playbackPositionMs) playbackPositionMs = position
                if (duration != playbackDurationMs) playbackDurationMs = duration
                if (controller.isPlaying) {
                    val levels = PlaybackWaveform.snapshot().toList()
                    if (levels != waveformLevels) waveformLevels = levels
                }
            }
            playbackUiHandler.postDelayed(this, if (controller?.isPlaying == true) 100L else 1_000L)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        AppLogger.write(this, "INFO", "application startup")
        theme = SettingsStore(this).theme
        setContent { CaolisTheme(theme) { CaolisApp(::play, ::nextTrack, ::previousTrack, ::togglePlayback, ::setVolume, ::seekTo, ::selectAudioOutput, ::scanProfileQr, audioOutputs, selectedAudioOutput, analyzedFeatures, profileImportRevision, nowPlaying, playing, playbackPositionMs, playbackDurationMs, waveformLevels, theme, ::selectTheme) } }
    }

    private fun selectTheme(value: String) {
        AppLogger.write(this, "INFO", "theme preference updated: $value")
        theme = value
        SettingsStore(this).theme = value
    }

    override fun onStart() {
        super.onStart()
        audioManager.registerAudioDeviceCallback(audioDeviceCallback, Handler(Looper.getMainLooper()))
        refreshAudioOutputs()
        playbackUiHandler.removeCallbacks(playbackUiTicker)
        playbackUiHandler.post(playbackUiTicker)
        val token = SessionToken(this, ComponentName(this, PlaybackService::class.java))
        val future = MediaController.Builder(this, token).buildAsync()
        future.addListener({
            runCatching {
                mediaController = future.get().also { controller ->
                    controller.addListener(object : Player.Listener {
                        override fun onIsPlayingChanged(isPlaying: Boolean) {
                            playing = isPlaying
                            if (!isPlaying) waveformLevels = List(PlaybackWaveform.BAR_COUNT) { 0f }
                        }

                        override fun onMediaItemTransition(mediaItem: MediaItem?, reason: Int) {
                            nowPlaying = playQueue.getOrNull(controller.currentMediaItemIndex)
                            if (reason == Player.MEDIA_ITEM_TRANSITION_REASON_AUTO && !SettingsStore(this@MainActivity).autoplay) controller.pause()
                        }
                    })
                    refreshAudioOutputs()
                }
            }
        }, Executor { it.run() })
    }

    override fun onStop() {
        playbackUiHandler.removeCallbacks(playbackUiTicker)
        audioManager.unregisterAudioDeviceCallback(audioDeviceCallback)
        mediaController?.release()
        mediaController = null
        super.onStop()
    }

    private fun play(track: Track, queue: List<Track>, wave: Boolean) {
        AppLogger.write(this, "INFO", "playback requested: source=${track.source}, queue_size=${queue.size}, wave=$wave")
        nowPlaying = track
        SettingsStore(this).addPlay(track.id)
        if (track.audioFeatures.isNotEmpty()) SettingsStore(this).recordAudioFeatures(track.audioFeatures)
        else analyzeTrack(track)
        playQueue = (queue.ifEmpty { listOf(track) }).distinctBy { it.id }
        val index = playQueue.indexOfFirst { it.id == track.id }.coerceAtLeast(0)
        mediaController?.apply {
            repeatMode = if (wave) Player.REPEAT_MODE_ALL else Player.REPEAT_MODE_OFF
            setMediaItems(playQueue.map(::mediaItem), index, 0L)
            prepare()
            play()
        }
        playing = true
    }

    private fun mediaItem(track: Track) = MediaItem.Builder()
        .setUri(track.mediaUri)
        .setMediaMetadata(MediaMetadata.Builder().setTitle(track.title).setArtist(track.artist).build())
        .build()

    private fun nextTrack() { mediaController?.let { if (it.hasNextMediaItem()) it.seekToNextMediaItem() } }
    private fun previousTrack() { mediaController?.let { if (it.hasPreviousMediaItem()) it.seekToPreviousMediaItem() } }

    private fun analyzeTrack(track: Track) {
        if (!analyzingTrackIds.add(track.id)) return
        lifecycleScope.launch {
            val features = withContext(Dispatchers.IO) { AudioFeatureAnalyzer.analyze(applicationContext, track.mediaUri) }
            analyzingTrackIds.remove(track.id)
            if (features != null) {
                trackFeatureStore.put(track.id, features)
                SettingsStore(this@MainActivity).recordAudioFeatures(features)
                analyzedFeatures = track.id to features
            }
        }
    }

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
        playbackPositionMs = target
    }

    private fun refreshAudioOutputs() {
        val settings = SettingsStore(this)
        val outputs = audioManager.getDevices(AudioManager.GET_DEVICES_OUTPUTS).map { device ->
            AudioOutput(device.id, PlaybackService.audioDeviceKey(device), device.productName.toString().ifBlank { audioDeviceLabel(device.type) })
        }
        audioOutputs = outputs
        val preferred = settings.audioOutputKey
        selectedAudioOutput = preferred.takeIf { key -> key.isNotBlank() && outputs.any { it.key == key } }.orEmpty()
        val id = outputs.firstOrNull { it.key == selectedAudioOutput }?.id ?: PlaybackService.DEFAULT_AUDIO_DEVICE_ID
        sendAudioOutputCommand(id)
    }

    private fun selectAudioOutput(key: String) {
        selectedAudioOutput = key
        SettingsStore(this).audioOutputKey = key
        val id = audioOutputs.firstOrNull { it.key == key }?.id ?: PlaybackService.DEFAULT_AUDIO_DEVICE_ID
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

private enum class Page { HOME, LIBRARY, ONLINE, FOR_YOU, MY_WAVE, FULL_PLAYER, SETTINGS, PROFILE }

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun CaolisApp(
    onPlay: (Track, List<Track>, Boolean) -> Unit,
    onNextTrack: () -> Unit,
    onPreviousTrack: () -> Unit,
    onTogglePlayback: () -> Unit,
    onSetVolume: (Float) -> Unit,
    onSeekTo: (Long) -> Unit,
    onSelectAudioOutput: (String) -> Unit,
    onScanProfileQr: () -> Unit,
    audioOutputs: List<AudioOutput>,
    selectedAudioOutput: String,
    analyzedFeatures: Pair<String, List<Float>>?,
    profileImportRevision: Int,
    nowPlaying: Track?,
    isPlaying: Boolean,
    playbackPositionMs: Long,
    playbackDurationMs: Long,
    waveformLevels: List<Float>,
    theme: String,
    onTheme: (String) -> Unit,
) {
    val context = LocalContext.current
    val store = remember { SettingsStore(context) }
    val localRepository = remember { LocalAudioRepository(context) }
    val onlineRepository = remember { OpenAudioRepository() }
    var language by remember { mutableStateOf(store.language) }
    var page by remember { mutableStateOf(Page.HOME) }
    var library by remember { mutableStateOf<List<Track>>(emptyList()) }
    var online by remember { mutableStateOf<List<Track>>(emptyList()) }
    var query by remember { mutableStateOf("") }
    var scanning by remember { mutableStateOf(false) }
    var searching by remember { mutableStateOf(false) }
    var searchError by remember { mutableStateOf(false) }
    var searchRevision by remember { mutableIntStateOf(0) }
    var selectedFolder by remember { mutableStateOf(store.folderUri?.let(Uri::parse)) }
    var volume by remember { mutableFloatStateOf(store.volume) }
    var autoplay by remember { mutableStateOf(store.autoplay) }
    var onboardingStep by remember { mutableIntStateOf(0) }
    var showOnboarding by remember { mutableStateOf(!store.onboardingComplete) }
    var profileName by remember { mutableStateOf(store.profileName) }
    val text = copy(language)

    LaunchedEffect(profileImportRevision) { profileName = store.profileName }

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
        if (page != Page.ONLINE || query.trim().length < 2) {
            online = emptyList()
            searching = false
            searchError = false
            return@LaunchedEffect
        }
        searching = true
        searchError = false
        AppLogger.write(context, "INFO", "online search started: query_length=${query.trim().length}")
        delay(300)
        val result = withContext(Dispatchers.IO) { runCatching { onlineRepository.search(query, store.likedIds()) } }
        online = result.getOrDefault(emptyList())
        searchError = result.isFailure
        if (result.isSuccess) AppLogger.write(context, "INFO", "online search completed: results=${online.size}")
        else AppLogger.write(context, "WARN", "online search failed", result.exceptionOrNull())
        searching = false
    }

    val visibleLocal = remember(library, query, page) {
        val base = if (page == Page.FOR_YOU || page == Page.MY_WAVE) {
            RecommendationEngine.rank(
                tracks = library,
                likedArtists = store.preferredArtists() + store.likedIds().mapNotNull { id -> library.firstOrNull { it.id == id }?.artist?.lowercase() },
                likedGenres = store.preferredGenres() + store.likedIds().mapNotNull { id -> library.firstOrNull { it.id == id }?.genre?.lowercase() },
                artistPlays = mergeCounts(store.artistPlays(), countsForTracks(library) { it.artist }),
                genrePlays = mergeCounts(store.genrePlays(), countsForTracks(library) { it.genre }),
                languagePlays = mergeCounts(store.languagePlays(), countsForTracks(library) { it.language }),
                trackPlays = store.playCounts(), recentlyPlayed = emptySet(), currentTrackId = nowPlaying?.id,
                audioProfile = store.audioProfile(),
            )
        } else library
        if (page == Page.LIBRARY && query.isNotBlank()) {
            base.filter { "${it.title} ${it.artist} ${it.album}".contains(query, ignoreCase = true) }
        } else base
    }

    Box(Modifier.fillMaxSize()) {
    Scaffold(
        contentWindowInsets = WindowInsets.navigationBars,
        topBar = {
            if (page != Page.FULL_PLAYER) TopAppBar(
                title = {
                    if (page == Page.ONLINE || page == Page.LIBRARY) {
                        OutlinedTextField(
                            value = query,
                            onValueChange = { query = it },
                            modifier = Modifier.fillMaxWidth(),
                            singleLine = true,
                            placeholder = { Text(if (page == Page.ONLINE) text.searchOnline else text.searchLibrary) },
                            leadingIcon = { Icon(Icons.Rounded.Search, null) },
                        )
                    } else {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            CaolisMark(Modifier.size(34.dp))
                            Spacer(Modifier.width(10.dp))
                            Column {
                                Text("Caolis", fontWeight = FontWeight.Bold, fontSize = 19.sp)
                                Text(text.tagline, color = Muted, fontSize = 9.sp, letterSpacing = 1.5.sp)
                            }
                        }
                    }
                },
                actions = {
                    if (page != Page.SETTINGS && page != Page.PROFILE) {
                        IconButton(onClick = { page = Page.PROFILE }) { Icon(Icons.Rounded.AccountCircle, text.profile) }
                        IconButton(onClick = { page = Page.SETTINGS }) { Icon(Icons.Rounded.Settings, text.settings) }
                    } else {
                        IconButton(onClick = { page = Page.HOME }) { Icon(Icons.Rounded.ArrowBack, text.back) }
                    }
                },
            )
        },
        bottomBar = {
            Column {
                if (nowPlaying != null && page != Page.FULL_PLAYER) PlayerDock(nowPlaying, isPlaying, playbackPositionMs, playbackDurationMs, onSeekTo, onPreviousTrack, onTogglePlayback, onNextTrack, onOpen = { page = Page.FULL_PLAYER })
                if (page !in listOf(Page.SETTINGS, Page.PROFILE, Page.FULL_PLAYER)) {
                    NavigationBar(containerColor = SurfaceOne) {
                        listOf(
                            Triple(Page.HOME, text.home, Icons.Rounded.Home),
                            Triple(Page.LIBRARY, text.library, Icons.Rounded.LibraryMusic),
                            Triple(Page.ONLINE, text.online, Icons.Rounded.Public),
                Triple(Page.FOR_YOU, text.forYou, Icons.Rounded.Recommend),
                Triple(Page.MY_WAVE, text.myWave, Icons.Rounded.GraphicEq),
                        ).forEach { (target, label, icon) ->
                            NavigationBarItem(
                                selected = page == target,
                                onClick = { page = target },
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
        when (page) {
            Page.HOME -> HomeScreen(padding, library, visibleLocal, text, scanning, onPickFolder = { folderPicker.launch(selectedFolder) }, onPlay = { onPlay(it, library, false) }, onLike = { track ->
                val next = !track.liked
                store.setLiked(track.id, next)
                library = library.map { if (it.id == track.id) it.copy(liked = next) else it }
            })
            Page.LIBRARY -> TrackScreen(padding, text, text.library, visibleLocal, text.emptyLibrary, text.addMusic, onPickFolder = { folderPicker.launch(selectedFolder) }, showFolderAction = true, onPlay = { onPlay(it, library, false) }, onLike = { track ->
                val next = !track.liked
                store.setLiked(track.id, next)
                library = library.map { if (it.id == track.id) it.copy(liked = next) else it }
            }, searching = false)
            Page.FOR_YOU -> TrackScreen(padding, text, text.forYou, visibleLocal, text.noRecommendations, text.addMusic, onPickFolder = { folderPicker.launch(selectedFolder) }, showFolderAction = true, onPlay = { onPlay(it, library, false) }, onLike = { track ->
                val next = !track.liked
                store.setLiked(track.id, next)
                library = library.map { if (it.id == track.id) it.copy(liked = next) else it }
            }, searching = false)
            Page.MY_WAVE -> MyWaveScreen(padding, visibleLocal, text, waveformLevels, onPlayTrack = { onPlay(it, visibleLocal, false) }, onLikeTrack = { track -> toggleLike(track, store, onLibrary = { t, liked -> library = library.map { if (it.id == t.id) it.copy(liked = liked) else it } }, onOnline = { t, liked -> online = online.map { if (it.id == t.id) it.copy(liked = liked) else it } }) }, onStartWave = { if (visibleLocal.isNotEmpty()) onPlay(visibleLocal.first(), visibleLocal, true) }, onOpenPlayer = { page = Page.FULL_PLAYER })
            Page.FULL_PLAYER -> FullPlayerScreen(padding, nowPlaying, isPlaying, playbackPositionMs, playbackDurationMs, waveformLevels, volume, text, onBack = { page = Page.MY_WAVE }, onSeek = onSeekTo, onVolume = { volume = it; store.volume = it; onSetVolume(it) }, onPrevious = onPreviousTrack, onToggle = onTogglePlayback, onNext = onNextTrack)
            Page.ONLINE -> TrackScreen(padding, text, text.online, online, if (searchError) text.searchFailed else if (query.length < 2) text.searchOpenAudio else text.noOnlineResults, text.searchOnline, onPickFolder = {}, showFolderAction = false, onPlay = { onPlay(it, online, false) }, onLike = { track -> toggleLike(track, store, onLibrary = { t, liked -> library = library.map { if (it.id == t.id) it.copy(liked = liked) else it } }, onOnline = { t, liked -> online = online.map { if (it.id == t.id) it.copy(liked = liked) else it } }) }, searching = searching, onRetry = { searchRevision++ })
            Page.SETTINGS -> SettingsScreen(
                padding, language, theme, autoplay, text, scanning, selectedFolder != null,
                audioOutputs, selectedAudioOutput, store.audioFeatureSamples(), store.audioProfile().size,
                store.languagePlays().toList().sortedByDescending { it.second }.take(3).joinToString(" · ") { "${it.first} (${it.second})" },
                onSelectAudioOutput, onLanguage = { language = it; store.language = it },
                onTheme = onTheme, onAutoplay = { autoplay = it; store.autoplay = it },
                onPickFolder = { folderPicker.launch(selectedFolder) },
            )
            Page.PROFILE -> ProfileScreen(
                padding = padding,
                text = text,
                profileName = profileName,
                profilePayload = remember(library, profileName, analyzedFeatures, profileImportRevision) { profilePayload(profileName, library, store) },
                onSaveProfile = { name -> store.profileName = name.trim().take(48); profileName = store.profileName },
                onScanProfile = onScanProfileQr,
            )
        }
    }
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

private fun countsForTracks(tracks: List<Track>, key: (Track) -> String): Map<String, Int> = tracks
    .filter { it.playCount > 0 && key(it).isNotBlank() }
    .groupBy { key(it).trim().lowercase() }
    .mapValues { (_, grouped) -> grouped.sumOf(Track::playCount).coerceAtMost(1_000_000) }

private fun mergeCounts(first: Map<String, Int>, second: Map<String, Int>): Map<String, Int> =
    (first.keys + second.keys).associateWith { key -> (first[key].orZero() + second[key].orZero()).coerceAtMost(1_000_000) }

private fun Int?.orZero() = this ?: 0

private fun toggleLike(
    track: Track,
    store: SettingsStore,
    onLibrary: (Track, Boolean) -> Unit,
    onOnline: (Track, Boolean) -> Unit,
) {
    val liked = !track.liked
    store.setLiked(track.id, liked)
    onLibrary(track, liked)
    onOnline(track, liked)
}

@Composable
private fun MyWaveScreen(padding: PaddingValues, tracks: List<Track>, text: Copy, waveformLevels: List<Float>, onPlayTrack: (Track) -> Unit, onLikeTrack: (Track) -> Unit, onStartWave: () -> Unit, onOpenPlayer: () -> Unit) {
    LazyColumn(Modifier.fillMaxSize().padding(padding), contentPadding = PaddingValues(18.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        item {
            Card(colors = CardDefaults.cardColors(containerColor = SurfaceTwo), shape = RoundedCornerShape(28.dp)) {
                Column(Modifier.fillMaxWidth().background(Brush.linearGradient(listOf(Color(0xFF29351C), SurfaceTwo, Ink))).padding(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    Text(text.myWave.uppercase(), color = Lime, fontSize = 11.sp, letterSpacing = 1.5.sp, fontWeight = FontWeight.Bold)
                    Text(text.waveHint, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold)
                    Waveform(waveformLevels, Modifier.fillMaxWidth().height(100.dp))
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
        items(tracks, key = { "wave-${it.id}" }) { track -> TrackLine(track, text, onPlayTrack) { onLikeTrack(track) } }
    }
}

@Composable
private fun FullPlayerScreen(padding: PaddingValues, track: Track?, playing: Boolean, positionMs: Long, durationMs: Long, waveformLevels: List<Float>, volume: Float, text: Copy, onBack: () -> Unit, onSeek: (Long) -> Unit, onVolume: (Float) -> Unit, onPrevious: () -> Unit, onToggle: () -> Unit, onNext: () -> Unit) {
    val context = LocalContext.current
    var showLyrics by remember(track?.id) { mutableStateOf(false) }
    var lyrics by remember(track?.id) { mutableStateOf<String?>(null) }
    var lyricsLoading by remember(track?.id) { mutableStateOf(false) }
    val timedLyrics = remember(lyrics) { parseTimedLyrics(lyrics.orEmpty()) }
    val activeLyric = timedLyrics.indexOfLast { it.first <= positionMs }
    val lyricList = rememberLazyListState()
    LaunchedEffect(activeLyric, timedLyrics.size) { if (activeLyric >= 0) lyricList.animateScrollToItem(activeLyric) }
    LaunchedEffect(showLyrics, track?.id) {
        val selected = track ?: return@LaunchedEffect
        if (showLyrics && lyrics == null) {
            lyricsLoading = true
            val result = withContext(Dispatchers.IO) { runCatching { LyricsRepository.get(selected)?.text } }
            lyrics = result.getOrNull()
            AppLogger.write(context, if (result.isFailure) "WARN" else "INFO", if (result.isFailure) "LRCLIB lyrics lookup failed" else "LRCLIB lyrics lookup completed: found=${lyrics != null}", result.exceptionOrNull())
            lyricsLoading = false
        }
    }
    Column(Modifier.fillMaxSize().padding(padding).padding(horizontal = 24.dp, vertical = 10.dp), verticalArrangement = Arrangement.SpaceBetween, horizontalAlignment = Alignment.CenterHorizontally) {
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
            IconButton(onClick = onBack) { Icon(Icons.Rounded.ArrowBack, text.back) }
            Text(text.myWave.uppercase(), color = Lime, fontSize = 11.sp, letterSpacing = 1.5.sp)
            Spacer(Modifier.size(48.dp))
        }
        Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(18.dp)) {
            if (track != null) TrackArtwork(track, Modifier.fillMaxWidth().widthIn(max = 260.dp).aspectRatio(1f))
            else Surface(Modifier.fillMaxWidth().widthIn(max = 260.dp).aspectRatio(1f), shape = RoundedCornerShape(28.dp), color = SurfaceTwo) { Box(contentAlignment = Alignment.Center) { Icon(Icons.Rounded.GraphicEq, null, tint = Lime, modifier = Modifier.size(56.dp)) } }
            Waveform(waveformLevels, Modifier.fillMaxWidth().height(52.dp))
            Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                Text(track?.title ?: text.myWave, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(track?.artist.orEmpty(), color = Muted, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            OutlinedButton(onClick = { showLyrics = true }, enabled = track != null) { Icon(Icons.Rounded.LibraryMusic, null); Spacer(Modifier.width(8.dp)); Text(text.lyricsButton) }
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(22.dp)) {
                IconButton(onClick = onPrevious) { Icon(Icons.Rounded.SkipPrevious, text.back, tint = Muted, modifier = Modifier.size(32.dp)) }
                Button(onClick = onToggle, modifier = Modifier.size(68.dp), shape = CircleShape, colors = ButtonDefaults.buttonColors(containerColor = Lime, contentColor = Ink)) { Icon(if (playing) Icons.Rounded.Pause else Icons.Rounded.PlayArrow, text.play, modifier = Modifier.size(34.dp)) }
                IconButton(onClick = onNext) { Icon(Icons.Rounded.SkipNext, text.play, tint = Muted, modifier = Modifier.size(32.dp)) }
            }
            SeekControl(positionMs, durationMs, text, onSeek)
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Icon(Icons.Rounded.Tune, null, tint = Muted, modifier = Modifier.size(18.dp))
                Slider(value = volume, onValueChange = onVolume, modifier = Modifier.weight(1f))
            }
        }
        Text("CAOLIS  ·  ${text.myWave.uppercase()}", color = Muted, fontSize = 10.sp, letterSpacing = 1.3.sp)
    }
    if (showLyrics) AlertDialog(
        onDismissRequest = { showLyrics = false }, containerColor = SurfaceTwo,
        title = { Text(text.lyricsButton) },
        text = {
            Column(Modifier.heightIn(max = 440.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                when {
                    lyricsLoading -> Text(text.lyricsLoading, color = Muted)
                    timedLyrics.isNotEmpty() -> {
                        AnimatedContent(targetState = activeLyric, label = "active-lyric") { index ->
                            Text(timedLyrics.getOrNull(index)?.second.orEmpty(), color = Lime, fontWeight = FontWeight.Bold, style = MaterialTheme.typography.titleMedium, modifier = Modifier.fillMaxWidth())
                        }
                        LazyColumn(state = lyricList, modifier = Modifier.heightIn(max = 380.dp), horizontalAlignment = Alignment.CenterHorizontally) {
                            items(timedLyrics.indices.toList(), key = { it }) { index ->
                                Text(timedLyrics[index].second, color = if (index == activeLyric) Lime else Muted, fontWeight = if (index == activeLyric) FontWeight.Bold else FontWeight.Normal, modifier = Modifier.fillMaxWidth().padding(vertical = 5.dp))
                            }
                        }
                    }
                    else -> Text(lyrics ?: text.lyricsUnavailable, color = Muted)
                }
            }
        },
        confirmButton = { TextButton(onClick = { showLyrics = false }) { Text(text.back) } },
    )
}

private fun parseTimedLyrics(raw: String): List<Pair<Long, String>> = raw.lineSequence().flatMap { line ->
    val timeTags = Regex("\\[(\\d+):(\\d{2})(?:\\.(\\d{2,3}))?]").findAll(line).toList()
    val words = Regex("\\[\\d+:\\d{2}(?:\\.\\d{2,3})?]").replace(line, "").trim()
    if (words.isBlank()) emptyList() else timeTags.map { tag ->
        val minutes = tag.groupValues[1].toLongOrNull() ?: 0L
        val seconds = tag.groupValues[2].toLongOrNull() ?: 0L
        val millis = tag.groupValues[3].padEnd(3, '0').take(3).toLongOrNull() ?: 0L
        (minutes * 60_000L + seconds * 1_000L + millis) to words
    }
}.sortedBy { it.first }.toList()

@Composable
private fun Waveform(levels: List<Float> = List(PlaybackWaveform.BAR_COUNT) { 0f }, modifier: Modifier = Modifier) {
    Canvas(modifier) {
        val count = PlaybackWaveform.BAR_COUNT
        val slot = size.width / count
        val barWidth = slot * .42f
        repeat(count) { index ->
            val amplitude = levels.getOrElse(index) { 0f }.coerceIn(0f, 1f)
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
                    Text("CAOLIS  ·  0${step + 1} / 03", color = Lime, fontSize = 11.sp, fontWeight = FontWeight.Bold, letterSpacing = 1.4.sp)
                }
                Column(verticalArrangement = Arrangement.spacedBy(14.dp)) {
                    Waveform(modifier = Modifier.fillMaxWidth().height(160.dp))
                    AnimatedContent(targetState = step, label = "intro-step") { current ->
                        Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            Text(text.introTitles[current], style = MaterialTheme.typography.headlineLarge, fontWeight = FontWeight.Bold)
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
                Text(text.greeting, color = Muted, fontSize = 11.sp, letterSpacing = 1.6.sp)
                Text(text.homeTitle, style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold)
            }
        }
        item {
            Card(
                colors = CardDefaults.cardColors(containerColor = SurfaceTwo),
                shape = RoundedCornerShape(28.dp),
            ) {
                Box(
                    Modifier.fillMaxWidth()
                        .background(Brush.linearGradient(listOf(Color(0xFF29351C), SurfaceTwo, Color(0xFF1E2616))))
                        .padding(22.dp),
                ) {
                    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                            Icon(Icons.Rounded.Audiotrack, null, tint = Lime, modifier = Modifier.size(16.dp))
                            Text(text.noAccount, color = Lime, fontWeight = FontWeight.Bold, fontSize = 10.sp, letterSpacing = 1.4.sp)
                        }
                        Text(text.heroTitle, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold)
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
                        Icon(Icons.Rounded.LibraryMusic, null, tint = Lime, modifier = Modifier.size(34.dp))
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
                Box(contentAlignment = Alignment.Center) { Icon(Icons.Rounded.LibraryMusic, null, tint = Lime) }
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
private fun TrackLine(track: Track, text: Copy, onPlay: (Track) -> Unit, onLike: () -> Unit) {
    Card(
        modifier = Modifier.fillMaxWidth().clickable { onPlay(track) },
        colors = CardDefaults.cardColors(containerColor = SurfaceOne),
        shape = RoundedCornerShape(18.dp),
    ) {
        Row(Modifier.padding(10.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            TrackArtwork(track, Modifier.size(52.dp))
            Column(Modifier.weight(1f)) {
                Text(track.title, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(track.artist.ifBlank { text.unknownArtist }, color = Muted, style = MaterialTheme.typography.bodySmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            IconButton(onClick = onLike) { Icon(if (track.liked) Icons.Rounded.Favorite else Icons.Rounded.FavoriteBorder, text.like, tint = if (track.liked) Lime else Muted) }
            Icon(Icons.Rounded.PlayArrow, text.play, tint = Lime)
        }
    }
}

@Composable
private fun TrackArtwork(track: Track, modifier: Modifier = Modifier) {
    val shape = RoundedCornerShape(13.dp)
    if (track.artworkUri != null) {
        AsyncImage(
            model = track.artworkUri,
            contentDescription = null,
            modifier = modifier.clip(shape),
            contentScale = ContentScale.Crop,
        )
    } else {
        Surface(modifier = modifier, shape = shape, color = Color(0xFF293021)) {
            Box(contentAlignment = Alignment.Center) { Icon(Icons.Rounded.Album, null, tint = Lime, modifier = Modifier.size(25.dp)) }
        }
    }
}

@Composable
private fun PlayerDock(track: Track, playing: Boolean, positionMs: Long, durationMs: Long, onSeek: (Long) -> Unit, onPrevious: () -> Unit, onToggle: () -> Unit, onNext: () -> Unit, onOpen: () -> Unit) {
    Card(
        Modifier.fillMaxWidth().padding(horizontal = 10.dp, vertical = 5.dp),
        shape = RoundedCornerShape(20.dp),
        colors = CardDefaults.cardColors(containerColor = Color(0xFF22281B)),
    ) {
        Row(Modifier.fillMaxWidth().clickable(onClick = onOpen).padding(horizontal = 10.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(9.dp)) {
            TrackArtwork(track, Modifier.size(44.dp))
            Column(Modifier.weight(1f)) {
                Text(track.title, maxLines = 1, overflow = TextOverflow.Ellipsis, fontSize = 12.sp, fontWeight = FontWeight.SemiBold)
                Text(track.artist, maxLines = 1, overflow = TextOverflow.Ellipsis, fontSize = 10.sp, color = Muted)
            }
            IconButton(onClick = onPrevious) { Icon(Icons.Rounded.SkipPrevious, null, tint = Muted) }
            IconButton(onClick = onToggle) { Icon(if (playing) Icons.Rounded.Pause else Icons.Rounded.PlayArrow, null, tint = Lime) }
            IconButton(onClick = onNext) { Icon(Icons.Rounded.SkipNext, null, tint = Muted) }
        }
        SeekControl(positionMs, durationMs, null, onSeek, Modifier.padding(horizontal = 10.dp))
    }
}

@Composable
private fun SeekControl(positionMs: Long, durationMs: Long, text: Copy?, onSeek: (Long) -> Unit, modifier: Modifier = Modifier) {
    val duration = durationMs.coerceAtLeast(0L)
    val position = positionMs.coerceIn(0L, duration.coerceAtLeast(1L))
    Column(modifier) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
            Text(formatTime(position), color = Muted, fontSize = 10.sp)
            Text(formatTime(duration), color = Muted, fontSize = 10.sp)
        }
        Slider(value = position.toFloat(), onValueChange = { onSeek(it.toLong()) }, valueRange = 0f..duration.coerceAtLeast(1L).toFloat(), enabled = duration > 0L)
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
) {
    LazyColumn(Modifier.fillMaxSize().padding(padding), contentPadding = PaddingValues(18.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        item { Text(text.settings, style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold) }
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
                SettingHint(Icons.Rounded.FolderOpen, if (scanning) text.scanning else if (hasFolder) text.folderSelected else text.emptyLibrary)
                Button(onClick = onPickFolder, colors = ButtonDefaults.buttonColors(containerColor = Lime, contentColor = Ink)) {
                    Icon(Icons.Rounded.Add, null); Spacer(Modifier.width(6.dp)); Text(text.addMusic)
                }
            }
        }
        item {
            SettingsCard(text.recommendations, text.recommendationHint) {
                SettingHint(Icons.Rounded.Language, languageStats.ifBlank { text.languageStats })
                SettingHint(Icons.Rounded.Tune, if (audioFeatureCount >= AudioFeatureAnalyzer.FEATURE_COUNT) text.profileLearned.format(audioFeatureCount, audioFeatureSamples) else text.profileLearning)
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
            Icon(Icons.Rounded.Tune, null, tint = Lime)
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
    val selected = outputs.firstOrNull { it.key == selectedKey }?.label ?: systemOutput
    Box {
        OutlinedButton(onClick = { expanded = true }, modifier = Modifier.fillMaxWidth()) {
            Icon(Icons.Rounded.Audiotrack, null, tint = Lime)
            Spacer(Modifier.width(8.dp))
            Text(selected, modifier = Modifier.weight(1f), maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        DropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
            DropdownMenuItem(text = { Text(systemOutput) }, onClick = { expanded = false; onSelect("") })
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
    profilePayload: String,
    onSaveProfile: (String) -> Unit,
    onScanProfile: () -> Unit,
) {
    var name by remember { mutableStateOf(profileName) }
    var showQr by remember { mutableStateOf(false) }
    var saved by remember { mutableStateOf(false) }
    LaunchedEffect(profileName) { name = profileName }
    Column(Modifier.fillMaxSize().padding(padding).padding(20.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Text(text.profile, style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold)
        Card(colors = CardDefaults.cardColors(containerColor = SurfaceOne), shape = RoundedCornerShape(24.dp)) {
            Column(Modifier.fillMaxWidth().padding(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Icon(Icons.Rounded.AccountCircle, null, tint = Lime, modifier = Modifier.size(52.dp))
                Text(text.localProfile, fontWeight = FontWeight.Bold, style = MaterialTheme.typography.titleLarge)
                Text(text.localProfileBody, color = Muted)
                OutlinedTextField(value = name, onValueChange = { name = it.take(48); saved = false }, label = { Text(text.profileNameField) }, singleLine = true, modifier = Modifier.fillMaxWidth())
                Button(onClick = { onSaveProfile(name); saved = true }, enabled = name.isNotBlank(), colors = ButtonDefaults.buttonColors(containerColor = Lime, contentColor = Ink)) { Text(text.signIn) }
                if (saved) Text(text.profileSaved, color = Lime, style = MaterialTheme.typography.bodySmall)
                OutlinedButton(onClick = onScanProfile, modifier = Modifier.fillMaxWidth()) { Icon(Icons.Rounded.Language, null); Spacer(Modifier.width(8.dp)); Text(text.scanQr) }
                if (profileName.isNotBlank()) {
                    OutlinedButton(onClick = { showQr = true }, modifier = Modifier.fillMaxWidth()) { Icon(Icons.Rounded.LibraryMusic, null); Spacer(Modifier.width(8.dp)); Text(text.showProfileQr) }
                } else {
                    Text(text.profileQrHelp, color = Muted, style = MaterialTheme.typography.bodySmall)
                }
                Text(text.profileQrHelp, color = Muted, style = MaterialTheme.typography.bodySmall)
            }
        }
    }
    if (showQr) {
        val encryptedQr by produceState<ProfileTransferCodec.EncryptedQr?>(null, profilePayload) {
            value = withContext(Dispatchers.Default) { ProfileTransferCodec.encryptPayload(profilePayload) }
        }
        if (encryptedQr == null) {
            AlertDialog(
                onDismissRequest = { showQr = false },
                containerColor = SurfaceTwo,
                title = { Text(text.showProfileQr) },
                text = { Text(text.profileQrHelp, color = Muted) },
                confirmButton = { TextButton(onClick = { showQr = false }) { Text(text.back) } },
            )
        } else {
        val bitmap = remember(encryptedQr!!.payload) {
            val matrix = MultiFormatWriter().encode(encryptedQr!!.payload, BarcodeFormat.QR_CODE, 600, 600)
            Bitmap.createBitmap(600, 600, Bitmap.Config.ARGB_8888).apply {
                for (y in 0 until 600) for (x in 0 until 600) setPixel(x, y, if (matrix[x, y]) android.graphics.Color.rgb(16, 19, 13) else android.graphics.Color.rgb(244, 248, 236))
            }
        }
        AlertDialog(
            onDismissRequest = { showQr = false },
            containerColor = SurfaceTwo,
            title = { Text(text.showProfileQr) },
            text = { Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(8.dp)) { Image(bitmap.asImageBitmap(), text.showProfileQr, Modifier.size(240.dp)); Text(text.profileQrHelp, color = Muted); Text("${text.accessCode}: ${encryptedQr!!.code}", fontWeight = FontWeight.Bold, color = Lime) } },
            confirmButton = { Button(onClick = { showQr = false }) { Text(text.back) } },
        )
        }
    }
}

private fun profilePayload(name: String, tracks: List<Track>, store: SettingsStore): String {
    fun playCounts(value: (Track) -> String): Map<String, Int> = tracks.filter { it.playCount > 0 }
        .groupBy { value(it).trim().lowercase() }
        .filterKeys(String::isNotBlank)
        .mapValues { (_, grouped) -> grouped.sumOf(Track::playCount).coerceAtMost(1_000_000) }
    val liked = tracks.filter(Track::liked)
    return ProfileTransferCodec.encode(
        ProfileTransfer(
            profileName = name,
            preferredArtists = store.preferredArtists() + liked.map { it.artist.trim().lowercase() }.filter(String::isNotBlank),
            preferredGenres = store.preferredGenres() + liked.map { it.genre.trim().lowercase() }.filter(String::isNotBlank),
            artistPlays = store.artistPlays() + playCounts(Track::artist),
            genrePlays = store.genrePlays() + playCounts(Track::genre),
            languagePlays = store.languagePlays() + playCounts(Track::language),
            audioFeatures = store.audioProfile(),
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

private data class Copy(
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
)

private fun copy(language: String) = if (language == "ru") Copy(
    tagline = "ЛИЧНАЯ МУЗЫКА", greeting = "ТВОЯ МУЗЫКАЛЬНАЯ ОРБИТА", home = "Главная", library = "Медиатека",
    online = "Онлайн", forYou = "Для тебя", myWave = "Моя волна", waveHint = "Непрерывный поток музыки под твой вкус", playWave = "Запустить мою волну", nowPlaying = "Сейчас играет", settings = "Настройки", profile = "Профиль", back = "Назад",
    searchLibrary = "Поиск в медиатеке", searchOnline = "Поиск открытой музыки", homeTitle = "Музыка, которая подходит тебе.",
    heroTitle = "Твоя музыка — твоя орбита.", heroBody = "Добавь свою коллекцию. Caolis наведёт в ней порядок и будет учитывать твои предпочтения.",
    noAccount = "БЕЗ АККАУНТА", addMusic = "Добавить музыку", emptyLibrary = "Медиатека пока пуста",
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
) else Copy(
    tagline = "PERSONAL AUDIO", greeting = "YOUR LISTENING SPACE", home = "Home", library = "Library", online = "Online",
    forYou = "For you", myWave = "My Wave", waveHint = "A continuous mix shaped by your listening", playWave = "Play My Wave", nowPlaying = "Now playing", settings = "Settings", profile = "Profile", back = "Back", searchLibrary = "Search your library",
    searchOnline = "Search open music", homeTitle = "Music that feels like yours.", heroTitle = "Make room for music that moves you.",
    heroBody = "Bring your collection in. Caolis will keep it organised and learn what you enjoy as you listen.",
    noAccount = "NO ACCOUNT REQUIRED", addMusic = "Add your music", emptyLibrary = "Your library is empty",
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
)
