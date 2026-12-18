import "@fontsource-variable/material-symbols-rounded";
import { Call, Events } from "@wailsio/runtime";
import { toDataURL } from "qrcode";
import jsQR from "jsqr";
import { FADE_SECONDS, playbackGain } from "./audio-envelope";
import { automaticOutput } from "./audio-output";
import { playFromGesture, trackMediaUrl } from "./playback-source";
import { artistNames, httpsUrl, mergeResults } from "./discovery";
import { AudioVisualizer } from "./visualizer";
import { AppService } from "../bindings/github.com/nanodevmc/caolis";
import type { Track as BackendTrack } from "../bindings/github.com/nanodevmc/caolis/internal/domain/models";
import type { State as BackendPlayerState } from "../bindings/github.com/nanodevmc/caolis/internal/player/models";
import type { Settings as BackendSettings } from "../bindings/github.com/nanodevmc/caolis/internal/preferences/models";

type Settings = Omit<BackendSettings, "musicFolders" | "likedTrackIds" | "quickActions" | "language"> & {
    musicFolders: string[];
    likedTrackIds: string[];
    quickActions: string[];
    language: "en" | "ru";
};
type PlayerState = Omit<BackendPlayerState, "queue"> & { queue: Track[] };
type Track = BackendTrack & { preview?: boolean; disliked?: boolean };

const messages = {
en: {home:"Home",library:"Library",liked:"Liked songs",recommendations:"For you",myWave:"My Wave",waveHint:"A continuous mix shaped by your listening",playWave:"Play My Wave",online:"Online",settings:"Settings",personalAudio:"PERSONAL AUDIO",collection:"Your collection",playlists:"All tracks",addFolder:"Add music folder",localFirst:"Your music, your space",localText:"No account needed. Your library and preferences stay on this device.",description:"Caolis — your personal music player.",greeting:"YOUR LISTENING SPACE",homeTitle:"Music that feels like yours.",homeText:"Bring your collection in. Caolis will keep it organised and learn what you enjoy as you listen.",addFirst:"Add your music",recent:"Recently added",recentHint:"Your local collection, ready to play",recs:"Picked for you",recsHint:"Suggestions shaped by your listening",allTracks:"All music",browse:"Choose a folder",noMatches:"No matches",noMatchesText:"Try another title or artist.",noLikes:"Nothing liked yet",noLikesText:"Tap the heart on any track to keep it close.",emptyLibrary:"Your library is empty",emptyLibraryText:"Add a music folder to scan local tracks. You can keep using the app while the scan runs.",search:"Search your library",searchOnline:"Search open music",onlineTitle:"Open music",onlineHint:"Full tracks shared under Creative Commons licences. Search terms are sent to Internet Archive. No account or key needed.",onlineEmpty:"Search a track, artist, or style.",onlineLoading:"Searching Internet Archive…",onlineNoResults:"No open tracks found. Try another search.",onlineSource:"Internet Archive · Creative Commons",trackLicense:"View licence",onlineError:"Online search is unavailable",language:"Language",english:"English",russian:"Russian",appearance:"Appearance",appearanceText:"Choose how Caolis looks and which language it uses.",playbackText:"Control what keeps running when the main window is hidden.",quickActionsText:"Choose which controls appear in the compact player.",theme:"Colour theme",darkLime:"Dark lime",darkOcean:"Ocean blue",darkViolet:"Soft violet",darkAmber:"Warm amber",autoplay:"Play next track automatically",playback:"Playback",hideTray:"Hide to tray when closing",keepRecs:"Keep recommendation signals active while hidden",quickActions:"Mini-player actions",folders:"Music folders",foldersText:"Only local folders you choose are scanned.",addAnother:"Add folder",remove:"Remove",settingsText:"Personal preferences are stored locally on this device.",like:"Like",queue:"Queue",nowPlaying:"NOW PLAYING",noTrack:"Choose a track",unknownArtist:"Unknown artist",hideMini:"Hide mini-player",openApp:"Open Caolis",openQuickAction:"Open app",searchEmpty:"Nothing here yet",folderAdded:"Folder added. Scanning in the background.",folderRemoved:"Folder removed from your library.",scanError:"Could not scan this folder.",clickToPlay:"Double-click or press play to listen.",close:"Close",noAccount:"No account required",shuffle:"Shuffle",previous:"Previous track",next:"Next track",playPause:"Play or pause",repeat:"Repeat",miniPlayer:"Mini-player",seek:"Seek",volume:"Volume",audioOutput:"Audio output",audioOutputHelp:"Choose a speaker or headset. Caolis follows the system default when that device disconnects.",systemDefault:"System default",unnamedOutput:"Audio device",outputUnsupported:"This Windows audio runtime does not expose device switching. The system default still works.",outputDisconnected:"Saved output is offline; using the system default until it reconnects.",outputChanged:"Audio output changed.",outputUnavailable:"Could not switch to that output.",introTitle:"Your music, on your terms",introLibrary:"Add a music folder and Caolis will scan it in the background. Your library stays on this device.",introDiscoveryTitle:"A soundtrack that fits you",introDiscovery:"Play and like tracks. Recommendations learn locally from artists, styles and languages in your listening history.",introControlTitle:"Everything within reach",introControl:"Use the player, queue, system tray and audio output settings. You can change speakers while Caolis stays open.",nextIntro:"Next",skipIntro:"Skip tour",profileTitle:"Personal profile",profileHelp:"Give your local profile a name. Scan its QR on Android to move your recommendation preferences.",profileName:"Profile name",saveProfile:"Save profile",showProfileQr:"Show pairing QR",profileSaved:"Profile saved on this device.",qrError:"Could not create the profile QR.",scanOnPhone:"Scan this code in Caolis on Android.",pairCode:"One-time access code",lyrics:"Lyrics",lyricsLoading:"Looking up lyrics…",lyricsUnavailable:"No lyrics were found for this track.",finishIntro:"Start listening",startupError:"Caolis could not start"},
ru: {home:"Главная",library:"Медиатека",liked:"Избранное",recommendations:"Для вас",online:"Онлайн",settings:"Настройки",personalAudio:"ЛИЧНАЯ МУЗЫКА",collection:"Твоя коллекция",playlists:"Все треки",addFolder:"Добавить папку",localFirst:"Твоя музыка — твоё пространство",localText:"Без аккаунта. Медиатека и настройки остаются на этом устройстве.",description:"Caolis — персональный музыкальный плеер.",greeting:"ТВОЁ МУЗЫКАЛЬНОЕ ПРОСТРАНСТВО",homeTitle:"Музыка, которая подходит тебе.",homeText:"Добавь свою коллекцию. Caolis наведёт в ней порядок и будет учитывать твои предпочтения.",addFirst:"Добавить музыку",recent:"Недавно добавлено",recentHint:"Твоя локальная коллекция уже готова к прослушиванию",recs:"Подобрано для тебя",recsHint:"Рекомендации на основе твоих прослушиваний",allTracks:"Вся музыка",browse:"Выбрать папку",noMatches:"Ничего не найдено",noMatchesText:"Попробуй другое название или имя исполнителя.",noLikes:"Пока нет избранного",noLikesText:"Нажми на сердечко у трека, чтобы сохранить его.",emptyLibrary:"Медиатека пока пуста",emptyLibraryText:"Добавь музыкальную папку для поиска локальных треков. Пока идёт сканирование, приложением можно пользоваться.",search:"Поиск по медиатеке",searchOnline:"Поиск открытой музыки",onlineTitle:"Открытая музыка",onlineHint:"Полные треки с лицензией Creative Commons. Поисковый запрос отправляется в Internet Archive. Аккаунт и ключ не нужны.",onlineEmpty:"Ищи трек, исполнителя или жанр.",onlineLoading:"Поиск в Internet Archive…",onlineNoResults:"Открытые треки не найдены. Попробуй другой запрос.",onlineSource:"Internet Archive · Creative Commons",trackLicense:"Лицензия",onlineError:"Онлайн-поиск недоступен",language:"Язык",english:"English",russian:"Русский",appearance:"Оформление",appearanceText:"Выберите язык и оформление Caolis.",playbackText:"Настройте работу приложения, когда главное окно скрыто.",quickActionsText:"Выберите кнопки для компактного плеера.",theme:"Цветовая тема",darkLime:"Тёмный лайм",darkOcean:"Синий океан",darkViolet:"Мягкий фиолетовый",darkAmber:"Тёплый янтарный",autoplay:"Автоматически включать следующий трек",playback:"Воспроизведение",hideTray:"Сворачивать в трей при закрытии",keepRecs:"Собирать сигналы для рекомендаций в фоне",quickActions:"Кнопки мини-плеера",folders:"Музыкальные папки",foldersText:"Сканируются только выбранные локальные папки.",addAnother:"Добавить папку",remove:"Убрать",settingsText:"Личные настройки хранятся на этом устройстве.",like:"Нравится",queue:"Очередь",nowPlaying:"СЕЙЧАС ИГРАЕТ",noTrack:"Выбери трек",unknownArtist:"Неизвестный исполнитель",hideMini:"Скрыть мини-плеер",openApp:"Открыть Caolis",openQuickAction:"Открыть приложение",searchEmpty:"Здесь пока пусто",folderAdded:"Папка добавлена. Сканирование идёт в фоне.",folderRemoved:"Папка удалена из медиатеки.",scanError:"Не удалось просканировать папку.",clickToPlay:"Дважды нажми на трек или кнопку воспроизведения.",close:"Закрыть",noAccount:"Аккаунт не нужен",shuffle:"Перемешать",previous:"Предыдущий трек",next:"Следующий трек",playPause:"Воспроизведение",repeat:"Повтор",miniPlayer:"Мини-плеер",seek:"Позиция трека",volume:"Громкость",audioOutput:"Аудиовыход",audioOutputHelp:"Выбери динамики или наушники. При отключении устройства Caolis вернётся к системному выводу.",systemDefault:"Системный вывод",unnamedOutput:"Аудиоустройство",outputUnsupported:"В этой версии Windows WebView нельзя выбрать устройство отдельно; работает системный вывод.",outputDisconnected:"Сохранённое устройство отключено. Пока используется системный вывод.",outputChanged:"Аудиовыход изменён.",outputUnavailable:"Не удалось переключить аудиовыход.",introTitle:"Музыка на твоих условиях",introLibrary:"Добавь музыкальную папку. Caolis просканирует её в фоне, а медиатека останется на этом устройстве.",introDiscoveryTitle:"Музыка под твой вкус",introDiscovery:"Слушай и отмечай любимые треки. Рекомендации учитывают исполнителей, стили и языки локально.",introControlTitle:"Всё нужное рядом",introControl:"Управляй плеером, очередью, треем и аудиовыходом. Динамики можно сменить, не закрывая Caolis.",nextIntro:"Далее",skipIntro:"Пропустить",profileTitle:"Локальный профиль",profileHelp:"Задай имя профилю на этом устройстве. Отсканируй QR в Android-версии, чтобы перенести музыкальные предпочтения.",profileName:"Имя профиля",saveProfile:"Сохранить профиль",showProfileQr:"Показать QR для переноса",profileSaved:"Профиль сохранён на устройстве.",qrError:"Не удалось создать QR-код профиля.",scanOnPhone:"Отсканируй этот QR на новом устройстве и введи код с этого экрана.",pairCode:"Одноразовый код",lyrics:"Текст песни",lyricsLoading:"Ищу текст песни…",lyricsUnavailable:"Для этого трека текст не найден.",finishIntro:"К прослушиванию",startupError:"Не удалось запустить Caolis"}
} as const;
const app = document.querySelector<HTMLDivElement>("#app")!;
const isMini = new URLSearchParams(location.search).has("mini");
let settings: Settings;
let tracks: Track[] = [];
let recommendations: Track[] = [];
let onlineTracks: Track[] = [];
let previousPlayerView = "my-wave";
let onlineSearchSequence = 0;
let onlineSearchTimer = 0;
let audioTrackID = "";
let loadingTrackID = "";
let audioLoadSequence = 0;
let playbackFailures = 0;
let selectionSequence = 0;
let knownOutputs = new Set<string>();
let automaticOutputId = "";
let outputRefreshSequence = 0;
let pendingResume: { id: string; seconds: number } | null = null;
let lastPositionSave = 0;
let onlineSearchLoading = false;
let profileStats: { languagePlays: Record<string, number | undefined> } = { languagePlays: {} };
let currentTrack: Track | null = null;
let playerState: PlayerState = { queue: [], currentId: "", isPlaying: false, repeat: false, shuffle: false, volume: 0.75, positionSeconds: 0 };
let activeView = "home";
let query = "";
let visibleLimit = 120;
let introStep = 0;
const audio = new Audio();
const visualizer = new AudioVisualizer(audio, async (id, samples, sampleRate) => {
    const bytes = new Uint8Array(samples.length * 4);
    const view = new DataView(bytes.buffer);
    samples.forEach((value, index) => view.setFloat32(index * 4, value, true));
    let binary = "";
    for (let offset = 0; offset < bytes.length; offset += 8192) {
        binary += String.fromCharCode(...bytes.subarray(offset, offset + 8192));
    }
    await Call.ByName("main.AppService.RecordAudioFeatures", id, btoa(binary), sampleRate);
});
audio.preload = "metadata";
let gainFrame = 0;
let transitionGain = 1;
let transitionSequence = 0;
function updateAudioGain() {
    const volume = Math.max(0, Math.min(1, playerState.volume)) * playbackGain(audio.currentTime, audio.duration) * transitionGain;
    if (Math.abs(audio.volume - volume) > 0.0005) audio.volume = volume;
}
async function fadeForTransition() {
    if (audio.paused || audio.ended) return;
    const sequence = ++transitionSequence;
    const started = performance.now();
    const initial = transitionGain;
    await new Promise<void>(resolve => {
        const fallback = window.setTimeout(() => {
            if (sequence === transitionSequence) { transitionGain = 0; updateAudioGain(); }
            resolve();
        }, 240);
        const step = (now: number) => {
            if (sequence !== transitionSequence) { window.clearTimeout(fallback); resolve(); return; }
            const progress = Math.min(1, (now - started) / 180);
            transitionGain = initial * (1 - progress);
            updateAudioGain();
            if (progress < 1) requestAnimationFrame(step);
            else { window.clearTimeout(fallback); resolve(); }
        };
        requestAnimationFrame(step);
    });
}
function resetTransition() {
    ++transitionSequence;
    transitionGain = 1;
    updateAudioGain();
}
function animateAudioGain() {
    if (audio.paused || audio.ended) { gainFrame = 0; return; }
    updateAudioGain();
    const fading = audio.currentTime < FADE_SECONDS ||
        (Number.isFinite(audio.duration) && audio.duration - audio.currentTime < FADE_SECONDS + 0.3);
    gainFrame = fading ? requestAnimationFrame(animateAudioGain) : 0;
}
audio.addEventListener("play", () => {
    cancelAnimationFrame(gainFrame);
    animateAudioGain();
});
audio.addEventListener("pause", () => { cancelAnimationFrame(gainFrame); gainFrame = 0; });

const translations = {
    en: messages.en,
    ru: {
        ...messages.ru,
        myWave: "Моя волна",
        waveHint: "Непрерывная подборка на основе твоих прослушиваний",
        playWave: "Запустить мою волну",
    },
} satisfies Record<"en" | "ru", Record<keyof typeof messages.en, string>>;
const t = (key: keyof typeof messages.en) => key === "clickToPlay"
    ? (settings?.language === "ru" ? "Нажми воспроизведение" : "Press play to listen")
    : translations[settings?.language ?? "en"][key];
function applyTheme(theme: string) {
    document.documentElement.dataset.theme = ["dark-lime", "dark-ocean", "dark-violet", "dark-amber"].includes(theme) ? theme : "dark-lime";
}
const genericError = (kind: "playback" | "folder" | "action" | "online") => {
    const text = {
        en: { playback: "Could not play this track", folder: "Could not update this folder", action: "That action could not be completed", online: "Online search failed. Check your connection and try again." },
        ru: { playback: "Не удалось воспроизвести трек", folder: "Не удалось изменить эту папку", action: "Не удалось выполнить действие", online: "Поиск не удался. Проверь подключение и попробуй снова." },
    };
    return text[settings?.language === "ru" ? "ru" : "en"][kind];
};
const safe = (value: string | undefined) => (value ?? "").replace(/[&<>"']/g, char => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", "\"": "&quot;", "'": "&#39;" })[char]!);
const icon = (name: string, extra = "") => `<span class="icon ${extra}" aria-hidden="true">${name}</span>`;
const duration = (seconds: number) => seconds > 0 ? `${Math.floor(seconds / 60)}:${String(Math.floor(seconds % 60)).padStart(2, "0")}` : "—:—";
const localArtwork = new Map<string, string>();
const artworkPending = new Set<string>();
const artworkQueue: string[] = [];
let artworkWorkers = 0;
const cover = (track?: Track | null, className = "cover") => {
    const url = track?.artworkUrl || (track && localArtwork.get(track.id)) || "";
    const pending = track?.source === "local" && !url && !localArtwork.has(track.id);
    return `<div class="${className}"${pending ? ` data-local-art="${safe(track.id)}"` : ""}>${url ? `<img src="${safe(url)}" alt="">` : icon("graphic_eq")}</div>`;
};

function queueLocalArtwork(id: string) {
    if (localArtwork.has(id) || artworkPending.has(id)) return;
    artworkPending.add(id);
    artworkQueue.push(id);
    const pump = () => {
        while (artworkWorkers < 3 && artworkQueue.length) {
            const next = artworkQueue.shift()!;
            artworkWorkers++;
            void Call.ByName("main.AppService.FindLocalArtwork", next).then((value: unknown) => {
                const url = typeof value === "string" && /^\/art\/[a-f0-9]{32}$/.test(value) ? value : "";
                localArtwork.set(next, url);
                document.querySelectorAll<HTMLElement>(`[data-local-art="${CSS.escape(next)}"]`).forEach(element => {
                    element.removeAttribute("data-local-art");
                    if (url) element.innerHTML = `<img src="${safe(url)}" alt="">`;
                });
            }).catch(() => { localArtwork.set(next, ""); }).finally(() => {
                artworkPending.delete(next);
                artworkWorkers--;
                pump();
            });
        }
    };
    pump();
}

function observeLocalArtwork() {
    if (!("IntersectionObserver" in window)) return;
    const visible = new IntersectionObserver(entries => {
        for (const entry of entries) {
            if (!entry.isIntersecting) continue;
            visible.unobserve(entry.target);
            const id = (entry.target as HTMLElement).dataset.localArt;
            if (id) queueLocalArtwork(id);
        }
    }, { rootMargin: "120px" });
    const observe = (node: Element) => {
        if (node.matches("[data-local-art]")) visible.observe(node);
        node.querySelectorAll("[data-local-art]").forEach(element => visible.observe(element));
    };
    observe(app);
    new MutationObserver(records => {
        for (const record of records) for (const node of record.addedNodes) {
            if (node instanceof Element) observe(node);
        }
    }).observe(app, { childList: true, subtree: true });
}
function renderMore(remaining: number) {
    if (remaining <= 0) return "";
    const label = settings.language === "ru" ? "Показать ещё" : "Show more";
    return `<button class="load-more" data-action="load-more">${icon("expand_more")} ${safe(label)} · ${remaining}</button>`;
}

const label = (en: string, ru: string) => settings?.language === "ru" ? ru : en;
let displayedTracks: Track[] = [];
let savedLikes: Track[] = [];
let artistName = "";
let artistInfo: { name: string; summary: string; pageUrl: string; artworkUrl: string; source: string } | null = null;
let artistTracks: Track[] = [];
let artistLoading = false;
let artistSequence = 0;
let artistPreviousView = "home";
let searchFailed = false;

function waveVisual(extra = "") {
    return `<canvas class="wave-visual ${extra}" data-wave width="960" height="160" aria-hidden="true"></canvas>`;
}

function artistLinks(track: Track) {
    const names = artistNames(track);
    return names.length ? names.map(name => `<button class="artist-link" data-artist="${safe(name)}">${safe(name)}</button>`).join('<span class="artist-separator"> · </span>') : safe(t("unknownArtist"));
}

function renderShell() {
    const previousScroll = document.querySelector<HTMLElement>(".scroll-area");
    const scrollTop = previousScroll?.dataset.renderedView === activeView ? previousScroll.scrollTop : 0;
    const navigation = [
        ["home", "home", "home"], ["search", "search", "search"], ["my-wave", "graphic_eq", "myWave"],
        ["liked", "favorite", "liked"], ["library", "library_music", "library"],
    ] as const;
    app.innerHTML = `<div class="app-shell">
      <aside class="sidebar">
        <div class="brand"><img src="/assets/caolis-mark.svg" alt=""><div><strong>Caolis</strong><small>${safe(t("personalAudio"))}</small></div></div>
        <div class="nav-label">${safe(t("collection"))}</div>
        <nav class="nav-list" aria-label="${safe(t("home"))}">${navigation.map(([view, glyph, key]) =>
            `<button class="nav-button ${activeView === view ? "active" : ""}" data-view="${view}">${icon(glyph)}<span>${safe(view === "search" ? label("Search", "Поиск") : t(key))}</span></button>`).join("")}</nav>
        <div class="sidebar-spacer"></div>
        <button class="nav-button ${activeView === "settings" ? "active" : ""}" data-view="settings">${icon("settings")}<span>${safe(t("settings"))}</span></button>
        <button class="sidebar-action" data-action="add-folder">${icon("create_new_folder")}<span>${safe(t("addFolder"))}</span></button>
      </aside>
      <section class="workspace">
        <header class="topbar">
          <label class="search-wrap">${icon("search")}<input id="search" type="search" value="${safe(query)}" placeholder="${safe(label("Search tracks locally and online", "Поиск треков в медиатеке и онлайн"))}" autocomplete="off"></label>
          <span class="topbar-spacer"></span>
          <button class="quiet-button" data-action="mini" title="${safe(t("miniPlayer"))}">${icon("picture_in_picture_alt")}</button>
          <button class="quiet-button" data-view="settings" title="${safe(t("settings"))}">${icon("settings")}</button>
          <button class="avatar" data-view="profile" title="${safe(t("profileTitle"))}">${safe((settings.profileName || "C").slice(0, 1).toUpperCase())}</button>
        </header>
        <div class="scroll-area"><main class="content" id="content"></main></div>
      </section>
    </div>${renderPlayerBar()}<div id="toast" class="toast" role="status" hidden></div>`;
    renderView();
    const scrollArea = document.querySelector<HTMLElement>(".scroll-area");
    if (scrollArea) scrollArea.scrollTop = scrollTop;
    if (localStorage.getItem("caolis:onboarding:complete") !== "1") app.insertAdjacentHTML("beforeend", renderOnboarding());
    if (activeView === "settings") void refreshAudioOutputs();
}

function progressControl(id: string) {
    const total = Number.isFinite(audio.duration) && audio.duration > 0 ? audio.duration : currentTrack?.durationSeconds ?? 0;
    const position = audio.currentTime || 0;
    return `<div class="progress-row"><span data-current-time>${duration(position)}</span><input id="${id}" data-seek type="range" min="0" max="1000" value="${total ? Math.min(1000, Math.round(position / total * 1000)) : 0}" aria-label="${safe(t("seek"))}" ${currentTrack ? "" : "disabled"}><span data-total-time>${duration(total)}</span></div>`;
}

function control(action: string, glyph: string, title: string, active = false, primary = false) {
    return `<button class="icon-button ${active ? "active" : ""} ${primary ? "primary-play" : ""}" data-action="${action}" title="${safe(title)}" aria-label="${safe(title)}">${icon(glyph)}</button>`;
}

function renderPlayerBar() {
    return `<footer class="playerbar">
      <div class="now-playing">
        <button class="now-art-button" data-action="fullscreen-player" aria-label="${safe(t("nowPlaying"))}">${cover(currentTrack, "now-cover")}</button>
        <div class="now-copy" data-action="fullscreen-player"><div class="now-title">${safe(currentTrack?.title ?? t("noTrack"))}</div><div class="now-artist">${safe(currentTrack?.artist || t("clickToPlay"))}</div></div>
        <button class="like-button ${currentTrack?.liked ? "liked" : ""}" data-action="like-current" aria-label="${safe(t("like"))}" ${currentTrack ? "" : "disabled"}>${icon(currentTrack?.liked ? "favorite" : "favorite_border")}</button>
      </div>
      <div class="player-controls"><div class="control-row">
        ${control("shuffle", "shuffle", t("shuffle"), playerState.shuffle)}
        ${control("previous", "skip_previous", t("previous"))}
        ${control("toggle-play", playerState.isPlaying ? "pause" : "play_arrow", t("playPause"), false, true)}
        ${control("next", "skip_next", t("next"))}
        ${control("repeat", "repeat", t("repeat"), playerState.repeat)}
      </div>${progressControl("seek")}</div>
      <div class="player-extra">${control("lyrics", "lyrics", t("lyrics"))}${control("queue", "queue_music", t("queue"))}${control("mini", "picture_in_picture_alt", t("miniPlayer"))}
        <div class="volume-wrap">${icon("volume_up")}<input id="volume" type="range" min="0" max="1" step="0.01" value="${playerState.volume}" aria-label="${safe(t("volume"))}"></div>
      </div>
    </footer>`;
}

function renderView() {
    const area = document.querySelector<HTMLElement>(".scroll-area");
    const scrollTop = area?.dataset.renderedView === activeView ? area.scrollTop : 0;
    renderViewContent();
    if (area) {
        area.dataset.renderedView = activeView;
        area.scrollTop = scrollTop;
    }
}

function renderViewContent() {
    const content = document.querySelector<HTMLElement>("#content");
    if (!content) return;
    if (activeView === "settings") { content.innerHTML = renderSettings(); return; }
    if (activeView === "profile") { content.innerHTML = renderProfile(); return; }
    if (activeView === "full-player") { content.innerHTML = renderFullPlayer(); return; }
    if (activeView === "artist") { content.innerHTML = renderArtist(); return; }
    const heading = (title: string, subtitle = "") => `<div class="view-heading"><h1>${safe(title)}</h1>${subtitle ? `<p>${safe(subtitle)}</p>` : ""}</div>`;
    const hero = () => `<section class="wave-hero">
      <div class="hero-label">${safe(t("myWave"))}</div><h2>${safe(t("waveHint"))}</h2>${waveVisual()}
      <div class="hero-actions"><button class="button-primary" data-action="play-wave" ${recommendations.length || tracks.length ? "" : "disabled"}>${icon("play_arrow")} ${safe(t("playWave"))}</button>
      <button class="button-secondary" data-action="fullscreen-player" ${currentTrack ? "" : "disabled"}>${safe(t("nowPlaying"))}</button></div>
    </section>`;
    if (activeView === "home" || activeView === "my-wave") {
        displayedTracks = recommendations.length ? recommendations : tracks.filter(track => !track.disliked);
        content.innerHTML = `${activeView === "home" ? heading(t("homeTitle"), t("homeText")) : ""}${hero()}
          <div class="section-head"><div><h2>${safe(t("recs"))}</h2><p>${safe(t("recsHint"))}</p></div></div>
          ${displayedTracks.length ? renderList(activeView === "home" ? displayedTracks.slice(0, 12) : displayedTracks) : renderEmpty(t("emptyLibrary"), t("emptyLibraryText"), "library_music", "add-folder")}`;
    } else if (activeView === "search") {
        displayedTracks = query.trim() ? mergeResults(tracks, onlineTracks, query) : tracks;
        const hint = onlineSearchLoading ? t("onlineLoading") : searchFailed ? label("Some sources are unavailable. Try again.", "Некоторые источники недоступны. Попробуй ещё раз.") : "";
        content.innerHTML = `${heading(label("Search tracks", "Поиск треков"), label("Your library and online sources", "Медиатека и онлайн-источники"))}
          ${hint ? `<p class="search-status" role="status">${safe(hint)}</p>` : ""}
          ${displayedTracks.length ? renderList(displayedTracks) : renderEmpty(query.trim() ? t("noMatches") : t("search"), query.trim() ? t("noMatchesText") : label("Enter a title or artist to search everywhere.", "Введи название или исполнителя для общего поиска."), "search")}
          ${searchFailed ? `<button class="button-secondary" data-action="retry-search">${icon("refresh")} ${safe(label("Retry", "Повторить"))}</button>` : ""}`;
    } else if (activeView === "liked" || activeView === "library" || activeView === "queue") {
        displayedTracks = activeView === "liked" ? savedLikes : activeView === "queue" ? playerState.queue : tracks;
        const title = activeView === "liked" ? t("liked") : activeView === "queue" ? t("queue") : t("library");
        content.innerHTML = `${heading(title)}${displayedTracks.length ? renderList(displayedTracks) : renderEmpty(
            activeView === "liked" ? t("noLikes") : t("emptyLibrary"), activeView === "liked" ? t("noLikesText") : t("emptyLibraryText"), "library_music", activeView === "library" ? "add-folder" : undefined)}`;
    }
}

function renderFullPlayer() {
    if (!currentTrack) return renderEmpty(t("noTrack"), t("clickToPlay"), "graphic_eq");
    return `<section class="full-player" aria-label="${safe(t("nowPlaying"))}">
      <header class="full-header"><button class="icon-button" data-action="close-fullscreen" aria-label="${safe(t("close"))}">${icon("arrow_back")}</button><span>${safe(t("nowPlaying"))}</span><div class="feedback-actions"><button class="dislike-button ${currentTrack.disliked ? "disliked" : ""}" data-dislike="${safe(currentTrack.id)}" aria-label="${safe(label("Dislike", "Дизлайк"))}" aria-pressed="${!!currentTrack.disliked}">${icon("thumb_down")}</button><button class="like-button ${currentTrack.liked ? "liked" : ""}" data-action="like-current" aria-label="${safe(t("like"))}">${icon(currentTrack.liked ? "favorite" : "favorite_border")}</button></div></header>
      <div class="full-body">${cover(currentTrack, "full-cover")}<div class="full-details">${waveVisual("large")}
        <div class="full-track"><h1>${safe(currentTrack.title)}</h1><p>${artistLinks(currentTrack)}</p></div>
        <button class="button-secondary lyrics-trigger" data-action="lyrics">${icon("lyrics")} ${safe(t("lyrics"))}</button>
        <div class="full-controls">${control("previous", "skip_previous", t("previous"))}${control("toggle-play", playerState.isPlaying ? "pause" : "play_arrow", t("playPause"), false, true)}${control("next", "skip_next", t("next"))}</div>
        ${progressControl("full-seek")}
      </div></div>
    </section>`;
}

function renderArtist() {
    displayedTracks = artistTracks;
    const url = httpsUrl(artistInfo?.pageUrl);
    const art = httpsUrl(artistInfo?.artworkUrl);
    return `<section class="artist-page"><button class="icon-button" data-action="back-view" aria-label="${safe(t("close"))}">${icon("arrow_back")}</button>
      <div class="artist-hero">${art ? `<img src="${safe(art)}" alt="">` : ""}<div><p class="greeting">${safe(label("Artist", "Исполнитель"))}</p><h1>${safe(artistName)}</h1>
      <p>${safe(artistInfo?.summary || (artistLoading ? label("Loading…", "Загрузка…") : label("Biography unavailable", "Описание недоступно")))}</p>
      ${url ? `<a class="text-action" href="${safe(url)}" target="_blank" rel="noopener noreferrer">${safe(artistInfo?.source || "Wikipedia")} ${icon("open_in_new")}</a>` : ""}</div></div>
      <div class="section-head"><h2>${safe(label("Artist tracks", "Треки исполнителя"))}</h2></div>
      ${artistTracks.length ? renderList(artistTracks) : renderEmpty(t("noMatches"), artistLoading ? t("onlineLoading") : t("noMatchesText"), "library_music")}</section>`;
}

function renderProfile() {
    const stats = Object.entries(profileStats.languagePlays).filter(([name]) => name).sort((a, b) => (b[1] ?? 0) - (a[1] ?? 0)).slice(0, 5);
    return `<div class="view-heading"><h1>${safe(t("profileTitle"))}</h1><p>${safe(t("profileHelp"))}</p></div>
      <div class="settings-grid"><section class="settings-card"><h3>${safe(t("profileName"))}</h3>
      <input id="profile-name" maxlength="48" value="${safe(settings.profileName || "")}" placeholder="Caolis">
      <button class="button-primary" data-action="save-profile">${icon("check")} ${safe(t("saveProfile"))}</button>
      <button class="button-secondary" data-action="profile-qr" ${settings.profileName?.trim() ? "" : "disabled"}>${icon("qr_code_2")} ${safe(t("showProfileQr"))}</button>
      <button class="button-secondary" data-action="import-profile">${icon("qr_code_scanner")} ${safe(label("Import profile", "Импорт профиля"))}</button></section>
      <section class="settings-card"><h3>${safe(label("Listening languages", "Языки прослушиваний"))}</h3>
      <p>${safe(stats.map(([name, count]) => `${name} · ${count}`).join("  /  ") || label("No listening statistics yet", "Статистики пока нет"))}</p></section></div>`;
}

function renderList(list: Track[]) {
    const shown = list.slice(0, visibleLimit);
    return `<div class="track-list">${shown.map(track => `<div class="track-row ${playerState.currentId === track.id ? "playing" : ""}" data-play="${safe(track.id)}">
      ${cover(track, "row-cover")}<div class="row-meta"><button class="row-title track-title-button" data-play="${safe(track.id)}">${safe(track.title)}</button><div class="row-artist">${artistLinks(track)}</div></div>
      <span class="row-duration">${duration(track.durationSeconds)}</span>
      <button class="icon-button row-lyrics" data-lyrics="${safe(track.id)}" aria-label="${safe(t("lyrics"))}" title="${safe(t("lyrics"))}">${icon("lyrics")}</button>
      <button class="like-button ${track.liked ? "liked" : ""}" data-like="${safe(track.id)}" aria-label="${safe(t("like"))}">${icon(track.liked ? "favorite" : "favorite_border")}</button>
      <button class="dislike-button ${track.disliked ? "disliked" : ""}" data-dislike="${safe(track.id)}" aria-label="${safe(label("Dislike", "Дизлайк"))}" aria-pressed="${!!track.disliked}">${icon("thumb_down")}</button>
      <button class="icon-button row-play" data-play="${safe(track.id)}" aria-label="${safe(t("playPause"))}">${icon(playerState.currentId === track.id && playerState.isPlaying ? "equalizer" : "play_arrow")}</button>
    </div>`).join("")}</div>${renderMore(list.length - shown.length)}`;
}

function renderEmpty(title: string, description: string, glyph: string, action?: string, className = "") {
    return `<section class="empty-state ${className}"><div class="empty-icon">${icon(glyph)}</div><h2>${safe(title)}</h2><p>${safe(description)}</p>
      ${action ? `<button class="button-primary" data-action="${safe(action)}">${icon("add")} ${safe(t("browse"))}</button>` : ""}</section>`;
}

function renderSettings() {
    return `<p class="greeting">${safe(t("localFirst"))}</p><h1 class="page-title">${safe(t("settings"))}</h1><div class="settings-grid">
      <section class="settings-card"><h3>${safe(t("appearance"))}</h3><p>${safe(t("appearanceText"))}</p><div class="setting-row"><label>${safe(t("language"))}</label><select id="language"><option value="en" ${settings.language === "en" ? "selected" : ""}>${safe(t("english"))}</option><option value="ru" ${settings.language === "ru" ? "selected" : ""}>${safe(t("russian"))}</option></select></div><div class="setting-row"><label for="theme">${safe(t("theme"))}</label><select id="theme"><option value="dark-lime" ${settings.theme === "dark-lime" ? "selected" : ""}>${safe(t("darkLime"))}</option><option value="dark-ocean" ${settings.theme === "dark-ocean" ? "selected" : ""}>${safe(t("darkOcean"))}</option><option value="dark-violet" ${settings.theme === "dark-violet" ? "selected" : ""}>${safe(t("darkViolet"))}</option><option value="dark-amber" ${settings.theme === "dark-amber" ? "selected" : ""}>${safe(t("darkAmber"))}</option></select></div></section>
      <section class="settings-card"><h3>${safe(t("profileTitle"))}</h3><p>${safe(t("profileHelp"))}</p><div class="setting-row"><label for="profile-name">${safe(t("profileName"))}</label><input id="profile-name" maxlength="48" value="${safe(settings.profileName ?? "")}" placeholder="Caolis"></div><button class="button-secondary" data-action="save-profile">${icon("check")} ${safe(t("saveProfile"))}</button><button class="button-primary" data-action="profile-qr" ${settings.profileName?.trim() ? "" : "disabled"}>${icon("qr_code_2")} ${safe(t("showProfileQr"))}</button></section>
      <section class="settings-card"><h3>${safe(t("audioOutput"))}</h3><p>${safe(label("Automatically use connected headphones, or choose an output.", "Автоматически подключать наушники или выбрать выход вручную."))}</p><div class="setting-row"><label for="audio-output">${safe(t("audioOutput"))}</label><select id="audio-output"><option value="auto">${safe(label("Automatic", "Автоматически"))}</option></select></div><p id="audio-output-status" class="setting-note" aria-live="polite"></p></section>
      <section class="settings-card"><h3>${safe(t("playback"))}</h3><p>${safe(t("playbackText"))}</p><div class="setting-row"><label>${safe(t("autoplay"))}</label><input class="switch" type="checkbox" data-pref="autoplay" ${settings.autoplay ? "checked" : ""}></div><div class="setting-row"><label>${safe(t("hideTray"))}</label><input class="switch" type="checkbox" data-pref="hideToTrayOnClose" ${settings.hideToTrayOnClose ? "checked" : ""}></div><div class="setting-row"><label>${safe(t("keepRecs"))}</label><input class="switch" type="checkbox" data-pref="keepRecommendationsInTray" ${settings.keepRecommendationsInTray ? "checked" : ""}></div></section>
      <section class="settings-card"><h3>${safe(t("folders"))}</h3><p>${safe(t("foldersText"))}</p><div class="folder-list">${settings.musicFolders.length ? settings.musicFolders.map(folder => `<div class="folder-chip">${icon("folder_open")}<span title="${safe(folder)}">${safe(folder)}</span><button data-remove-folder="${safe(folder)}" aria-label="${safe(t("remove"))}">${icon("close")}</button></div>`).join("") : `<div class="folder-chip">${icon("folder_off")}<span>${safe(t("emptyLibrary"))}</span></div>`}</div><button class="button-secondary" data-action="add-folder">${icon("add")} ${safe(t("addAnother"))}</button></section>
      <section class="settings-card"><h3>${safe(t("quickActions"))}</h3><p>${safe(t("quickActionsText"))}</p>${[["like", "favorite"],["queue", "queue_music"],["open-app", "open_in_new"],["settings", "settings"],["previous", "skip_previous"],["next", "skip_next"],["shuffle", "shuffle"]].map(([key, glyph]) => `<div class="setting-row"><label>${icon(glyph)} ${safe(t((key === "open-app" ? "openQuickAction" : key) as keyof typeof messages.en))}</label><input class="switch" type="checkbox" data-quick="${key}" ${settings.quickActions.includes(key) ? "checked" : ""}></div>`).join("")}</section>
    </div>`;
}

async function showProfileQr() {
    try {
        const bundle = await AppService.ExportProfileBundle();
        const encrypted = await AppService.EncryptProfileBundle(bundle);
        const dataUrl = await toDataURL(encrypted.payload, { errorCorrectionLevel: "M", margin: 2, width: 360, color: { dark: "#10130d", light: "#f4f8ec" } });
        const modal = document.createElement("div");
        modal.className = "intro-backdrop profile-qr-backdrop";
        modal.innerHTML = `<section class="intro-card profile-qr-card" role="dialog" aria-modal="true"><div class="intro-step">CAOLIS  ·  PROFILE</div><h2>${safe(t("showProfileQr"))}</h2><p>${safe(t("scanOnPhone"))}</p><img class="profile-qr" src="${dataUrl}" alt="${safe(t("showProfileQr"))}"><p class="pairing-code"><strong>${safe(t("pairCode"))}: ${safe(encrypted.code)}</strong></p><button class="button-primary" data-close-qr>${icon("close")} ${safe(t("close"))}</button></section>`;
        modal.addEventListener("click", event => {
            if ((event.target as HTMLElement).closest("[data-close-qr]") || event.target === modal) modal.remove();
        });
        app.appendChild(modal);
    } catch (error) {
        console.error("Could not create profile QR", error);
        showToast(t("qrError"));
    }
}

function showImportProfile() {
    const modal = document.createElement("div");
    modal.className = "dialog-backdrop";
    modal.innerHTML = `<section class="dialog-card" role="dialog" aria-modal="true" aria-labelledby="import-title">
      <h2 id="import-title">${safe(label("Import profile", "Импорт профиля"))}</h2>
      <p>${safe(label("Choose a QR image or paste its contents, then enter the code shown on the other device.", "Выбери изображение QR или вставь его содержимое и введи код с другого устройства."))}</p>
      <label class="dialog-field">${safe(label("QR image", "Изображение QR"))}<input type="file" accept="image/*" id="qr-file"></label>
      <label class="dialog-field">${safe(label("QR contents", "Содержимое QR"))}<textarea id="qr-payload" rows="3" maxlength="12000" autocomplete="off"></textarea></label>
      <label class="dialog-field">${safe(t("pairCode"))}<input id="qr-code" type="password" inputmode="numeric" pattern="[0-9]{8}|[0-9]{16}" maxlength="16" autocomplete="off"></label>
      <p class="dialog-status" role="status"></p><div class="dialog-actions">
      <button class="button-secondary" data-cancel>${safe(t("close"))}</button>
      <button class="button-primary" data-import>${safe(label("Import", "Импортировать"))}</button></div></section>`;
    const payload = modal.querySelector<HTMLTextAreaElement>("#qr-payload")!;
    const code = modal.querySelector<HTMLInputElement>("#qr-code")!;
    const status = modal.querySelector<HTMLElement>(".dialog-status")!;
    const button = modal.querySelector<HTMLButtonElement>("[data-import]")!;
    const fail = () => { status.textContent = label("Could not read the QR or verify the code.", "Не удалось прочитать QR или проверить код."); };
    const codeLength = (value: string) => value.startsWith("caolis-profile:v3:") ? 16 : value.startsWith("caolis-profile:v2:") ? 8 : 0;
    modal.querySelector<HTMLInputElement>("#qr-file")!.addEventListener("change", async event => {
        const file = (event.target as HTMLInputElement).files?.[0];
        if (!file) return;
        try {
            if (file.size > 20 * 1024 * 1024) throw Error("Image too large");
            const bitmap = await createImageBitmap(file);
            try {
                const scale = Math.min(1, 2048 / Math.max(bitmap.width, bitmap.height));
                const canvas = document.createElement("canvas");
                canvas.width = Math.max(1, Math.round(bitmap.width * scale));
                canvas.height = Math.max(1, Math.round(bitmap.height * scale));
                const context = canvas.getContext("2d", { willReadFrequently: true });
                if (!context) throw Error("Canvas unavailable");
                context.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
                const data = context.getImageData(0, 0, canvas.width, canvas.height);
                const result = jsQR(data.data, data.width, data.height);
                if (!result || !codeLength(result.data)) throw Error("Invalid QR");
                payload.value = result.data;
                status.textContent = "";
            } finally { bitmap.close(); }
        } catch { fail(); }
    });
    modal.addEventListener("click", async event => {
        if (event.target === modal || (event.target as HTMLElement).closest("[data-cancel]")) { modal.remove(); return; }
        if (!(event.target as HTMLElement).closest("[data-import]")) return;
        const digits = codeLength(payload.value.trim());
        if (!digits || code.value.length !== digits || !/^[0-9]+$/.test(code.value)) { fail(); return; }
        button.disabled = true;
        try {
            await AppService.ImportProfileBundle(payload.value.trim(), code.value);
            modal.remove();
            await refreshProfileStats();
            await refreshRecommendations();
            renderShell();
            showToast(t("profileSaved"));
        } catch { fail(); }
        finally { button.disabled = false; }
    });
    app.appendChild(modal);
    code.focus();
}

type LyricsRecord = { plainLyrics?: string; syncedLyrics?: string; trackName?: string; artistName?: string; source?: string };

async function showLyrics(track: Track | null | undefined = currentTrack) {
    if (!track) return;
    let stopSync = () => {};
    let request = 0;
    const modal = document.createElement("div");
    modal.className = "dialog-backdrop lyrics-backdrop";
    modal.innerHTML = `<section class="dialog-card lyrics-card" role="dialog" aria-modal="true" aria-labelledby="lyrics-title">
      <h2 id="lyrics-title">${safe(t("lyrics"))}</h2><p class="lyrics-track">${safe(track.title)} · ${safe(track.artist)}</p>
      <form class="lyrics-search" hidden><label class="dialog-field">${safe(label("Track title", "Название трека"))}<input name="title" maxlength="160" value="${safe(track.title)}"></label>
      <label class="dialog-field">${safe(label("Artist", "Исполнитель"))}<input name="artist" maxlength="160" value="${safe(track.artist)}"></label>
      <button class="button-primary" type="submit">${safe(label("Find lyrics", "Найти текст"))}</button></form>
      <div class="lyrics-content" role="region" tabindex="0" aria-label="${safe(t("lyrics"))}"></div><p class="lyrics-source"></p>
      <div class="dialog-actions"><button class="button-secondary" data-edit>${icon("edit")} ${safe(label("Edit search", "Изменить запрос"))}</button>
      <button class="button-secondary" data-close>${safe(t("close"))}</button></div></section>`;
    const body = modal.querySelector<HTMLElement>(".lyrics-content")!;
    const form = modal.querySelector<HTMLFormElement>("form")!;
    const source = modal.querySelector<HTMLElement>(".lyrics-source")!;
    const close = () => { ++request; stopSync(); modal.remove(); document.removeEventListener("keydown", keydown); };
    const keydown = (event: KeyboardEvent) => { if (event.key === "Escape") close(); };
    document.addEventListener("keydown", keydown);
    const lookup = async (title: string, artist: string, original: boolean) => {
        const sequence = ++request;
        stopSync();
        body.textContent = t("lyricsLoading");
        source.textContent = "";
        try {
            const record = await AppService.GetLyrics(title, artist, original ? track.album : "", original ? track.durationSeconds : 0) as LyricsRecord | null;
            if (!modal.isConnected || sequence !== request) return;
            const lyrics = record?.syncedLyrics || record?.plainLyrics || "";
            const lines = lyrics.split(/\r?\n/).flatMap(line => {
                const pattern = /\[(\d+):(\d{2})(?:\.(\d{2,3}))?\]/g;
                const stamps = [...line.matchAll(pattern)];
                const text = line.replace(pattern, "").trim();
                return stamps.map(stamp => ({ at: Number(stamp[1]) * 60 + Number(stamp[2]) + Number("0." + (stamp[3] || "0")), text }));
            }).filter(line => line.text).sort((a, b) => a.at - b.at);
            if (lines.length) {
                body.innerHTML = lines.map((line, i) => `<div class="lyrics-line" data-line="${i}">${safe(line.text)}</div>`).join("");
                let active = -1;
                const elements = Array.from(body.querySelectorAll<HTMLElement>(".lyrics-line"));
                const sync = () => {
                    if (currentTrack?.id !== track.id || isMini) return;
                    let low = 0, high = lines.length;
                    while (low < high) {
                        const mid = (low + high) >>> 1;
                        if (lines[mid].at <= audio.currentTime) low = mid + 1;
                        else high = mid;
                    }
                    const next = low - 1;
                    if (next === active) return;
                    if (active >= 0) elements[active].classList.remove("active");
                    active = next;
                    const line = elements[next];
                    if (line) {
                        line.classList.add("active");
                        body.scrollTop = line.offsetTop - (body.clientHeight - line.clientHeight) / 2;
                    }
                };
                sync();
                audio.addEventListener("timeupdate", sync);
                audio.addEventListener("seeked", sync);
                stopSync = () => {
                    audio.removeEventListener("timeupdate", sync);
                    audio.removeEventListener("seeked", sync);
                };
            } else body.textContent = lyrics || t("lyricsUnavailable");
            source.textContent = record?.source || "";
        } catch {
            if (modal.isConnected && sequence === request) body.textContent = t("lyricsUnavailable");
        }
    };
    modal.addEventListener("click", event => {
        const target = event.target as HTMLElement;
        if (target === modal || target.closest("[data-close]")) close();
        else if (target.closest("[data-edit]")) form.hidden = !form.hidden;
    });
    form.addEventListener("submit", event => {
        event.preventDefault();
        const fields = new FormData(form);
        const title = String(fields.get("title") || "").trim();
        if (!title) return;
        form.hidden = true;
        void lookup(title, String(fields.get("artist") || "").trim(), false);
    });
    app.appendChild(modal);
    await lookup(track.title, track.artist, true);
}

function renderOnboarding() {
    const steps = [
        [t("introTitle"), t("introLibrary")],
        [t("introDiscoveryTitle"), t("introDiscovery")],
        [t("introControlTitle"), t("introControl")],
    ];
    const [title, body] = steps[introStep];
    return `<div class="intro-backdrop" role="dialog" aria-modal="true" aria-labelledby="intro-title"><section class="intro-card" key="${introStep}"><img src="/assets/caolis-mark.svg" alt=""><div class="wave-visual intro-wave" aria-hidden="true">${Array.from({length: 64}, (_, i) => `<i style="--i:${i};--h:${18 + ((i * 41 + 9) % 70)}%"></i>`).join("")}</div><div class="intro-step">${safe(String(introStep + 1).padStart(2, "0"))} / 03</div><h2 id="intro-title">${safe(title)}</h2><p>${safe(body)}</p><div class="intro-progress"><span style="width:${((introStep + 1) / steps.length) * 100}%"></span></div><div class="intro-actions"><button class="button-quiet" data-intro="skip">${safe(t("skipIntro"))}</button><button class="button-primary" data-intro="next">${safe(introStep === steps.length - 1 ? t("finishIntro") : t("nextIntro"))} ${icon(introStep === steps.length - 1 ? "check" : "arrow_forward")}</button></div></section></div>`;
}

function finishOnboarding() {
    localStorage.setItem("caolis:onboarding:complete", "1");
    document.querySelector(".intro-backdrop")?.remove();
}

function showToast(message: string) {
    const toast = document.querySelector<HTMLDivElement>("#toast");
    if (!toast) return;
    toast.textContent = message;
    toast.hidden = false;
    window.setTimeout(() => { if (toast.textContent === message) toast.hidden = true; }, 2600);
}

async function prepareAudio() {
    await visualizer.prepare();
    await refreshAudioOutputs();
}

async function refreshAudioOutputs() {
    const select = document.querySelector<HTMLSelectElement>("#audio-output");
    const status = document.querySelector<HTMLParagraphElement>("#audio-output-status");
    const sequence = ++outputRefreshSequence;
    if (!navigator.mediaDevices?.enumerateDevices) {
        if (status) status.textContent = t("outputUnsupported");
        return;
    }
    try {
        const devices = (await navigator.mediaDevices.enumerateDevices()).filter(device => device.kind === "audiooutput" && device.deviceId !== "default" && device.deviceId !== "communications");
        if (sequence !== outputRefreshSequence) return;
        const preferred = localStorage.getItem("caolis:audio-output") ?? "";
        const mode = localStorage.getItem("caolis:audio-output-mode") ?? (preferred ? "manual" : "auto");
        const available = devices.some(device => device.deviceId === preferred);
        automaticOutputId = automaticOutput(devices, knownOutputs, automaticOutputId);
        knownOutputs = new Set(devices.map(device => device.deviceId));
        const selected = mode === "auto" ? automaticOutputId : mode === "manual" && available ? preferred : "";
        if (select) {
            select.innerHTML = `<option value="auto">${safe(label("Automatic", "Автоматически"))}</option><option value="system">${safe(t("systemDefault"))}</option>${devices.map(device => `<option value="${safe(device.deviceId)}">${safe(device.label || t("unnamedOutput"))}</option>`).join("")}`;
            select.value = mode === "manual" && available ? preferred : mode === "system" ? "system" : "auto";
        }
        let supported = false;
        try { supported = await applyAudioOutput(selected); }
        catch (error) {
            if (mode !== "auto" || !selected) throw error;
            console.warn("Automatic output unavailable; using system default", error);
            automaticOutputId = "";
            supported = await applyAudioOutput("");
        }
        if (select) select.disabled = !supported && devices.length === 0;
        if (status) status.textContent = !supported ? t("outputUnsupported") : mode === "manual" && !available ? t("outputDisconnected") : "";
    } catch (error) {
        console.warn("Audio output discovery failed", error);
        if (status) status.textContent = t("outputUnsupported");
    }
}

async function applyAudioOutput(deviceId: string): Promise<boolean> {
    const sinkAudio = audio as HTMLAudioElement & { setSinkId?: (sinkId: string) => Promise<void> };
    if (await visualizer.setSink(deviceId)) return true;
    if (!visualizer.hasContext && sinkAudio.setSinkId) { await sinkAudio.setSinkId(deviceId); return true; }
    return false;
}

async function selectAudioOutput(choice: string) {
    try {
        const mode = choice === "auto" ? "auto" : choice === "system" ? "system" : "manual";
        const deviceId = mode === "manual" ? choice : mode === "auto" ? automaticOutputId : "";
        const supported = await applyAudioOutput(deviceId);
        if (!supported && mode === "manual") {
            showToast(t("outputUnsupported"));
            await refreshAudioOutputs();
            return;
        }
        localStorage.setItem("caolis:audio-output-mode", mode);
        localStorage.setItem("caolis:audio-output", mode === "manual" ? choice : "");
        const status = document.querySelector<HTMLParagraphElement>("#audio-output-status");
        if (status) status.textContent = t("outputChanged");
    } catch (error) {
        console.error("Could not change audio output", error);
        showToast(t("outputUnavailable"));
        await refreshAudioOutputs();
    }
}

async function setCurrent(track: Track, autoplay = true) {
    const previousId = currentTrack?.id;
    currentTrack = track;
    if (audioTrackID === track.id && previousId !== track.id) {
        ++audioLoadSequence;
        loadingTrackID = "";
        resetTransition();
    }
    if (!isMini && audioTrackID !== track.id && loadingTrackID !== track.id) {
        const sequence = ++audioLoadSequence;
        loadingTrackID = track.id;
        try {
            if (audioTrackID && !audio.paused) await fadeForTransition();
            if (sequence !== audioLoadSequence || currentTrack?.id !== track.id) return;
            audio.pause();
            audioTrackID = "";
            resetTransition();
            visualizer.setTrack(track.id, (track.audioFeatures?.length ?? 0) === 128);
            audio.src = trackMediaUrl(track.id, !!track.streamUrl);
            audioTrackID = track.id;
            pendingResume = !playerState.isPlaying && playerState.currentId === track.id && playerState.positionSeconds > 0
                ? { id: track.id, seconds: playerState.positionSeconds } : null;
            audio.load();
            updateAudioGain();
            if (playerState.isPlaying && playerState.currentId === track.id && autoplay) {
                void audio.play().catch(() => showToast(t("clickToPlay")));
            }
        } catch (error) {
            if (sequence === audioLoadSequence) console.error("Could not load track", error);
        } finally {
            if (sequence === audioLoadSequence) loadingTrackID = "";
        }
    }
    if (isMini || audioTrackID === track.id) visualizer.setTrack(track.id, (track.audioFeatures?.length ?? 0) === 128);
    renderPlayer();
    renderView();
}

function renderPlayer() {
    const existing = document.querySelector(".playerbar");
    if (existing) existing.outerHTML = renderPlayerBar();
    if (isMini) renderMini();
    else {
        const toggle = document.querySelector<HTMLElement>(".full-player [data-action=toggle-play] .icon");
        if (toggle) toggle.textContent = playerState.isPlaying ? "pause" : "play_arrow";
    }
}

function renderMini() {
    if (!settings) return;
    const miniActions: Record<string, [string, string, string]> = {
        like: ["favorite", "like-current", t("like")],
        queue: ["queue_music", "queue", t("queue")],
        "open-app": ["open_in_full", "main", t("openApp")],
        settings: ["settings", "settings", t("settings")],
        previous: ["skip_previous", "previous", t("previous")],
        next: ["skip_next", "next", t("next")],
        shuffle: ["shuffle", "shuffle", t("recommendations")],
    };
    const actions = settings.quickActions.slice(0, 4).map(key => {
        const [glyph, action, label] = miniActions[key] ?? miniActions.like;
        return `<button class="icon-button" data-action="${action}" title="${safe(label)}">${icon(glyph)}</button>`;
    }).join("");
    app.innerHTML = `<main class="mini-shell"><section class="mini-card">
      <header class="mini-drag-handle">${cover(currentTrack, "mini-cover")}
        <div class="mini-meta"><h1>${safe(currentTrack?.title ?? t("noTrack"))}</h1><p>${safe(currentTrack?.artist || t("clickToPlay"))}</p></div>
        <button class="icon-button mini-close" data-action="hide-mini" aria-label="${safe(t("hideMini"))}">${icon("close")}</button>
      </header><div class="mini-actions">${actions}<button class="icon-button primary-play" data-action="toggle-play" title="${safe(t("playPause"))}" aria-label="${safe(t("playPause"))}">${icon(playerState.isPlaying ? "pause" : "play_arrow")}</button></div>
    </section></main>`;
}

async function playTrack(id: string) {
    const track = displayedTracks.find(item => item.id === id);
    if (!track) return;
    const sequence = ++selectionSequence;
    const previous = currentTrack;
    const prime = !isMini && (audio.paused || audio.ended);
    playbackFailures = 0;
    void prepareAudio();
    if (prime) {
        ++audioLoadSequence;
        loadingTrackID = "";
        const reuse = audioTrackID === id;
        currentTrack = track;
        audioTrackID = id;
        visualizer.setTrack(id, (track.audioFeatures?.length ?? 0) === 128);
        resetTransition();
        void playFromGesture(audio, id, !!track.streamUrl, reuse).catch(() => {
            if (sequence === selectionSequence) showToast(t("clickToPlay"));
        });
    }
    try { await AppService.PlaySelection(id, displayedTracks.map(item => item.id)); }
    catch {
        if (sequence !== selectionSequence) return;
        if (prime) {
            audio.pause();
            audioTrackID = "";
            currentTrack = previous;
        }
        resetTransition();
        renderPlayer();
        renderView();
        showToast(genericError("playback"));
    }
}

async function handleAction(action: string, target?: HTMLElement) {
    if (action === "load-more") {
        visibleLimit += 120;
        renderView();
    } else if (action === "retry-search") {
        await searchOnline(query);
    } else if (action === "back-view") {
        activeView = artistPreviousView;
        ++artistSequence;
        renderShell();
    } else if (action === "import-profile") {
        showImportProfile();
    } else if (action === "save-profile") {
        const name = document.querySelector<HTMLInputElement>("#profile-name")?.value.trim() ?? "";
        try {
            await AppService.UpdateProfileName(name);
            settings.profileName = name;
            showToast(t("profileSaved"));
        } catch { showToast(genericError("action")); }
    } else if (action === "profile-qr") {
        if (settings.profileName?.trim()) await showProfileQr();
    } else if (action === "play-wave") {
        const wave = recommendations.length ? recommendations : tracks.filter(track => !track.disliked);
        if (!wave.length) return;
        playbackFailures = 0;
        void prepareAudio();
        try { playerState.repeat = true; await AppService.SetPlaybackOptions(true, playerState.shuffle); await AppService.PlayWave(wave.map(track => track.id)); }
        catch { showToast(genericError("playback")); }
    } else if (action === "fullscreen-player") {
        previousPlayerView = activeView;
        activeView = "full-player"; renderShell();
        if (!matchMedia("(prefers-reduced-motion: reduce)").matches) {
            document.querySelector(".full-player")?.animate(
                [{ transform: "translateY(28px)" }, { transform: "translateY(0)" }],
                { duration: 260, easing: "cubic-bezier(.2,.8,.2,1)" },
            );
        }
    } else if (action === "close-fullscreen") {
        const player = document.querySelector(".full-player");
        if (player && !matchMedia("(prefers-reduced-motion: reduce)").matches) {
            await player.animate(
                [{ transform: "translateY(0)" }, { transform: "translateY(36px)" }],
                { duration: 220, easing: "ease-in", fill: "forwards" },
            ).finished.catch(() => undefined);
        }
        activeView = previousPlayerView; renderShell();
    } else if (action === "lyrics") {
        void showLyrics();
    } else if (action === "add-folder") {
        try { const folder = await AppService.SelectMusicFolder(settings.language); if (folder) showToast(t("folderAdded")); }
        catch { showToast(genericError("folder")); }
    } else if (action === "toggle-play") {
        if (!isMini) void prepareAudio();
        const resume = !isMini && !playerState.isPlaying && !!currentTrack && audioTrackID === currentTrack.id && audio.paused;
        if (resume) void audio.play().catch(() => showToast(t("clickToPlay")));
        let isPlaying: boolean;
        try { isPlaying = await AppService.TogglePlayback(); }
        catch {
            if (resume) audio.pause();
            showToast(genericError("playback"));
            return;
        }
        playerState.isPlaying = isPlaying;
        if (!isMini) {
            if (isPlaying && currentTrack && audioTrackID !== currentTrack.id) void setCurrent(currentTrack, true);
            else if (isPlaying && audioTrackID === currentTrack?.id && audio.paused) void audio.play().catch(() => showToast(t("clickToPlay")));
            else if (!isPlaying) audio.pause();
        }
        renderPlayer();
    } else if (action === "next") {
        try { await AppService.NextTrack(); } catch { resetTransition(); showToast(genericError("playback")); }
    } else if (action === "previous") {
        try { await AppService.PreviousTrack(); } catch { resetTransition(); showToast(genericError("playback")); }
    } else if (action === "shuffle" || action === "repeat") {
        if (action === "shuffle") playerState.shuffle = !playerState.shuffle;
        else playerState.repeat = !playerState.repeat;
        await AppService.SetPlaybackOptions(playerState.repeat, playerState.shuffle);
        renderPlayer();
    } else if (action === "like-current" && currentTrack) {
        await toggleLike(currentTrack.id);
    } else if (action === "queue") {
        await AppService.OpenQueue();
    } else if (action === "settings") {
        await AppService.OpenSettings();
    } else if (action === "mini") {
        await AppService.ToggleMiniPlayer();
    } else if (action === "hide-mini") {
        await AppService.HideMiniPlayer();
    } else if (action === "main") {
        await AppService.ShowMain();
    }
    if (target?.dataset.view) { activeView = target.dataset.view; renderShell(); }
}

async function toggleLike(id: string) {
    try {
        const liked = await AppService.ToggleLike(id);
        const update = (track: Track) => track.id === id ? { ...track, liked, disliked: liked ? false : track.disliked } : track;
        tracks = tracks.map(update);
        onlineTracks = onlineTracks.map(update);
        artistTracks = artistTracks.map(update);
        if (currentTrack?.id === id) currentTrack = update(currentTrack);
        await refreshSavedLikes();
        await refreshRecommendations();
        if (isMini) renderMini();
        else renderShell();
    } catch { showToast(genericError("action")); }
}

async function toggleDislike(id: string) {
    const track = displayedTracks.find(item => item.id === id) ?? (currentTrack?.id === id ? currentTrack : undefined);
    if (!track) return;
    const disliked = !track.disliked;
    try {
        await AppService.SetTrackDisliked(id, disliked);
        const update = (item: Track) => item.id === id ? { ...item, disliked, liked: disliked ? false : item.liked } : item;
        tracks = tracks.map(update);
        onlineTracks = onlineTracks.map(update);
        artistTracks = artistTracks.map(update);
        if (currentTrack?.id === id) currentTrack = update(currentTrack);
        await refreshSavedLikes();
        await refreshRecommendations();
        renderPlayer();
        renderView();
    } catch { showToast(genericError("action")); }
}

function bindEvents() {
    observeLocalArtwork();
    app.addEventListener("error", event => {
        const image = event.target as HTMLImageElement;
        if (!(image instanceof HTMLImageElement) || !image.matches(".cover img, .now-cover img, .row-cover img, .mini-cover img, .full-cover img")) return;
        const parent = image.parentElement;
        image.remove();
        if (parent) parent.innerHTML = icon("graphic_eq");
    }, true);
    app.addEventListener("click", async event => {
        if ((event.target as HTMLElement).closest("a")) return;
        const target = (event.target as HTMLElement).closest<HTMLElement>("[data-action],[data-view],[data-play],[data-like],[data-dislike],[data-lyrics],[data-remove-folder],[data-intro],[data-artist]");
        if (!target) return;
        if (target.dataset.intro) {
            if (target.dataset.intro === "skip" || introStep === 2) finishOnboarding();
            else { introStep += 1; const overlay = document.querySelector(".intro-backdrop"); if (overlay) overlay.outerHTML = renderOnboarding(); }
            return;
        }
        if (target.dataset.artist) { await openArtist(target.dataset.artist); return; }
        if (target.dataset.lyrics) {
            const id = target.dataset.lyrics;
            const track = [...displayedTracks, ...tracks, ...onlineTracks, ...playerState.queue].find(item => item.id === id);
            if (track) void showLyrics(track);
            return;
        }
        if (target.dataset.dislike) { await toggleDislike(target.dataset.dislike); return; }
        if (target.dataset.play) { await playTrack(target.dataset.play); return; }
        if (target.dataset.like) { await toggleLike(target.dataset.like); return; }
        if (target.dataset.removeFolder) {
            try { await AppService.RemoveMusicFolder(target.dataset.removeFolder); showToast(t("folderRemoved")); }
            catch { showToast(genericError("folder")); }
            return;
        }
        if (target.dataset.view) {
            activeView = target.dataset.view;
            if (activeView === "profile") await refreshProfileStats();
            if (activeView === "liked") await refreshSavedLikes();
            renderShell();
            if (activeView === "search") {
                document.querySelector<HTMLInputElement>("#search")?.focus();
                if (query.trim().length >= 2) void searchOnline(query);
            }
            return;
        }
        if (target.dataset.action) await handleAction(target.dataset.action, target);
    });
    app.addEventListener("change", async event => {
        const target = event.target as HTMLInputElement | HTMLSelectElement;
        if (target.id === "language") {
            await AppService.UpdateLanguage(target.value);
            settings.language = target.value as "en" | "ru";
            document.documentElement.lang = settings.language;
            document.querySelector<HTMLMetaElement>('meta[name="description"]')?.setAttribute("content", t("description"));
            renderShell();
        } else if (target.id === "theme") {
            settings.theme = target.value;
            applyTheme(settings.theme);
            await AppService.UpdateTheme(settings.theme);
        } else if (target.dataset.pref === "autoplay") {
            settings.autoplay = (target as HTMLInputElement).checked;
            await AppService.UpdateAutoplay(settings.autoplay);
        } else if (target.id === "audio-output") {
            await selectAudioOutput(target.value);
        } else if (target.dataset.pref === "hideToTrayOnClose") {
            settings.hideToTrayOnClose = (target as HTMLInputElement).checked;
            await AppService.UpdateHideToTray(settings.hideToTrayOnClose);
        } else if (target.dataset.pref === "keepRecommendationsInTray") {
            settings.keepRecommendationsInTray = (target as HTMLInputElement).checked;
            await AppService.UpdateTrayRecommendations(settings.keepRecommendationsInTray);
        } else if (target.dataset.quick) {
            const action = target.dataset.quick;
            const checked = (target as HTMLInputElement).checked;
            if (checked && settings.quickActions.length >= 6) {
                (target as HTMLInputElement).checked = false;
                showToast(label("Choose up to six actions", "Можно выбрать до шести кнопок"));
                return;
            }
            settings.quickActions = checked ? [...settings.quickActions, action] : settings.quickActions.filter(item => item !== action);
            await AppService.UpdateQuickActions(settings.quickActions);
        } else if (target.id === "volume") {
            const value = Number(target.value);
            playerState.volume = value;
            updateAudioGain();
            await AppService.SetVolume(value);
        }
    });
    app.addEventListener("input", event => {
        const target = event.target as HTMLInputElement;
        if (target.id === "search") {
            query = target.value;
            visibleLimit = 120;
            ++onlineSearchSequence;
            onlineTracks = [];
            onlineSearchLoading = false;
            searchFailed = false;
            if (activeView !== "search") {
                activeView = "search";
                document.querySelectorAll<HTMLElement>("[data-view]").forEach(button => button.classList.toggle("active", button.dataset.view === "search"));
            }
            renderView();
            window.clearTimeout(onlineSearchTimer);
            onlineSearchTimer = window.setTimeout(() => { void searchOnline(query); }, 300);
        }
        if (target.id === "volume") { playerState.volume = Number(target.value); updateAudioGain(); }
        if (target.hasAttribute("data-seek") && Number.isFinite(audio.duration) && audio.duration > 0) audio.currentTime = (Number(target.value) / 1000) * audio.duration;
    });
    const savePosition = () => {
        if (isMini || pendingResume || audioTrackID !== playerState.currentId || !audioTrackID ||
            !Number.isFinite(audio.currentTime) || audio.ended) return;
        lastPositionSave = performance.now();
        void AppService.SavePlaybackPosition(audioTrackID, audio.currentTime).catch(() => undefined);
    };
    audio.addEventListener("timeupdate", () => {
        updateAudioGain();
        if (!gainFrame && !audio.paused && Number.isFinite(audio.duration) &&
            audio.duration - audio.currentTime < FADE_SECONDS + 0.3) animateAudioGain();
        if (!audio.paused && performance.now() - lastPositionSave >= 4000) savePosition();
        document.querySelectorAll<HTMLInputElement>("[data-seek]").forEach(seek => {
            if (Number.isFinite(audio.duration) && audio.duration > 0) seek.value = String(Math.round(audio.currentTime / audio.duration * 1000));
        });
        document.querySelectorAll<HTMLElement>("[data-current-time]").forEach(current => { current.textContent = duration(audio.currentTime); });
    });
    audio.addEventListener("seeked", savePosition);
    audio.addEventListener("pause", savePosition);
    window.addEventListener("pagehide", savePosition);
    audio.addEventListener("loadedmetadata", () => {
        updateAudioGain();
        if (pendingResume && pendingResume.id === audioTrackID) {
            const seconds = pendingResume.seconds;
            pendingResume = null;
            if (Number.isFinite(audio.duration) && seconds < audio.duration) audio.currentTime = seconds;
        }
        if (currentTrack && Number.isFinite(audio.duration) && audio.duration > 0 && audio.duration < 35) {
            audio.pause();
            void AppService.AutoNextTrack().catch(() => undefined);
            return;
        }
        document.querySelectorAll<HTMLElement>("[data-total-time]").forEach(total => { total.textContent = duration(audio.duration); });
    });
    audio.addEventListener("ended", async () => {
        try {
            if (settings.autoplay) await AppService.AutoNextTrack();
            else await AppService.TogglePlayback();
        } catch { playerState.isPlaying = false; renderPlayer(); }
    });
    audio.addEventListener("playing", () => { playbackFailures = 0; });
    audio.addEventListener("error", () => {
        if (!audioTrackID || !playerState.isPlaying) return;
        playbackFailures++;
        if (playbackFailures < Math.max(1, playerState.queue.length)) {
            void AppService.AutoNextTrack().catch(() => showToast(genericError("playback")));
        } else {
            showToast(genericError("playback"));
            void AppService.TogglePlayback().catch(() => undefined);
        }
    });
    navigator.mediaDevices?.addEventListener?.("devicechange", () => { void refreshAudioOutputs(); });

    Events.On("library:updated", event => { tracks = event.data as Track[]; visibleLimit = 120; void refreshRecommendations(); void refreshSavedLikes(); renderView(); });
    Events.On("library:error", () => showToast(t("scanError")));
    Events.On("player:track", event => {
        if (event.data) { void setCurrent(event.data as Track); return; }
        ++audioLoadSequence;
        loadingTrackID = audioTrackID = "";
        currentTrack = null;
        pendingResume = null;
        audio.pause();
        audio.removeAttribute("src");
        audio.load();
        renderPlayer();
        renderView();
    });
    Events.On("player:state", event => {
        playerState = event.data as PlayerState;
        if (!isMini) {
            updateAudioGain();
            if (playerState.isPlaying && currentTrack && audioTrackID === playerState.currentId && audioTrackID === currentTrack.id && audio.paused) void audio.play().catch(() => undefined);
            else if (!playerState.isPlaying) audio.pause();
        }
        renderPlayer();
    });
    Events.On("settings:updated", event => { settings = event.data as Settings; applyTheme(settings.theme); if (!isMini) renderShell(); else renderMini(); });
    Events.On("app:navigate", event => { if (!isMini && (event.data === "settings" || event.data === "queue")) { activeView = event.data as string; renderShell(); } });
}

async function refreshRecommendations() {
    try { recommendations = ((await AppService.GetRecommendations()) ?? []).map(item => item.track); renderView(); }
    catch (error) { console.error("recommendations unavailable", error); }
}

async function searchOnline(term: string) {
    const sequence = ++onlineSearchSequence;
    const sources = ["zaycev", "audius", "archive", "commons"];
    onlineSearchLoading = false;
    searchFailed = false;
    onlineTracks = [];
    if (term.trim().length < 2) {
        renderView();
        return;
    }
    onlineSearchLoading = true;
    renderView();
    await Promise.all(sources.map(async source => {
        try {
            const found = await AppService.SearchOnlineSource(term, source);
            if (sequence !== onlineSearchSequence) return;
            const byId = new Map(onlineTracks.map(track => [track.id, track]));
            for (const track of found ?? []) byId.set(track.id, track);
            onlineTracks = [...byId.values()];
        } catch {
            if (sequence === onlineSearchSequence) searchFailed = true;
        } finally {
            if (sequence === onlineSearchSequence && activeView === "search") renderView();
        }
    }));
    if (sequence === onlineSearchSequence) {
        onlineSearchLoading = false;
        if (activeView === "search") renderView();
    }
}

async function openArtist(name: string) {
    if (activeView !== "artist") artistPreviousView = activeView;
    artistName = name;
    artistInfo = null;
    artistTracks = [];
    artistLoading = true;
    activeView = "artist";
    const sequence = ++artistSequence;
    renderShell();
    const normalized = name.toLocaleLowerCase().trim();
    const matchesArtist = (track: Track) => artistNames(track).some(artist => artist.toLocaleLowerCase().trim() === normalized);
    const found = new Map<string, Track>();
    for (const track of tracks.filter(matchesArtist)) found.set(track.id, track);
    artistTracks = [...found.values()];
    const info = AppService.GetArtistInfo(name, settings.language).then(value => {
        if (sequence === artistSequence) { artistInfo = value; if (activeView === "artist") renderView(); }
    }).catch(() => undefined);
    await Promise.all([info, ...["zaycev", "audius", "archive", "commons"].map(async source => {
        try {
            const result = await AppService.SearchOnlineSource(name, source);
            if (sequence !== artistSequence) return;
            for (const track of result ?? []) if (matchesArtist(track)) found.set(track.id, track);
            artistTracks = [...found.values()];
            if (activeView === "artist") renderView();
        } catch { /* Other sources may still return results. */ }
    })]);
    if (sequence === artistSequence) {
        artistLoading = false;
        if (activeView === "artist") renderView();
    }
}

async function refreshSavedLikes() {
    savedLikes = (await AppService.GetLikedTracks()) ?? [];
}

async function refreshProfileStats() {
    const result = await AppService.GetProfileStats();
    profileStats = { languagePlays: result.languagePlays ?? {} };
}

async function start() {
    try {
        void AppService.WriteLog("INFO", "frontend startup");
        const saved = await AppService.GetSettings();
        settings = { ...saved, musicFolders: saved.musicFolders ?? [], likedTrackIds: saved.likedTrackIds ?? [], quickActions: saved.quickActions ?? [], language: saved.language === "ru" ? "ru" : "en" };
        applyTheme(settings.theme);
        document.documentElement.lang = settings.language;
        document.title = "Caolis";
        document.querySelector<HTMLMetaElement>('meta[name="description"]')?.setAttribute("content", t("description"));
        tracks = (await AppService.GetLibrary()) ?? [];
        const savedPlayerState = await AppService.GetPlayerState();
        playerState = { ...savedPlayerState, queue: savedPlayerState.queue ?? [] };
        updateAudioGain();
        currentTrack = playerState.queue.find(track => track.id === playerState.currentId) ?? tracks.find(track => track.id === playerState.currentId) ?? null;
        await refreshSavedLikes();
        bindEvents();
        await refreshAudioOutputs();
        if (isMini) renderMini();
        else renderShell();
        if (!isMini && currentTrack) void setCurrent(currentTrack, true);
        await refreshRecommendations();
    } catch (error) {
        app.innerHTML = `<section class="empty-state"><div class="empty-icon">${icon("error")}</div><h2>${safe(t("startupError"))}</h2></section>`;
        console.error(error);
    }
}

const originalConsole = { error: console.error.bind(console), warn: console.warn.bind(console) };
console.error = (...values: unknown[]) => {
    originalConsole.error(...values);
    void AppService.WriteLog("ERROR", values.map(value => value instanceof Error ? value.message : String(value)).join(" ").slice(0, 2_000));
};
console.warn = (...values: unknown[]) => {
    originalConsole.warn(...values);
    void AppService.WriteLog("WARN", values.map(value => value instanceof Error ? value.message : String(value)).join(" ").slice(0, 2_000));
};
window.addEventListener("error", event => void AppService.WriteLog("ERROR", `uncaught UI error: ${event.message}`));
window.addEventListener("unhandledrejection", event => void AppService.WriteLog("ERROR", `unhandled UI rejection: ${String(event.reason)}`));

void start();


