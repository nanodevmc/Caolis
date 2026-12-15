import "@fontsource-variable/material-symbols-rounded";
import { Events } from "@wailsio/runtime";
import { toDataURL } from "qrcode";
import { AppService } from "../bindings/github.com/nanodevmc/caolis";
import type { Track } from "../bindings/github.com/nanodevmc/caolis/internal/domain/models";
import type { State as BackendPlayerState } from "../bindings/github.com/nanodevmc/caolis/internal/player/models";
import type { Settings as BackendSettings } from "../bindings/github.com/nanodevmc/caolis/internal/preferences/models";

type Settings = Omit<BackendSettings, "musicFolders" | "likedTrackIds" | "quickActions" | "language"> & {
    musicFolders: string[];
    likedTrackIds: string[];
    quickActions: string[];
    language: "en" | "ru";
};
type PlayerState = Omit<BackendPlayerState, "queue"> & { queue: Track[] };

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
let onlineSearchSequence = 0;
let onlineSearchTimer = 0;
let audioTrackID = "";
let loadingTrackID = "";
let audioLoadSequence = 0;
let onlineSearchLoading = false;
let currentTrack: Track | null = null;
let playerState: PlayerState = { queue: [], currentId: "", isPlaying: false, repeat: false, shuffle: false, volume: 0.75 };
let activeView = "home";
let query = "";
let visibleLimit = 120;
let trackSearchIndex = new Map<string, string>();
let introStep = 0;
const audio = new Audio();
audio.preload = "metadata";

const t = (key: keyof typeof messages.en) => messages[settings?.language ?? "en"][key] ?? messages.en[key];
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
const cover = (track?: Track | null, className = "cover") => `<div class="${className}">${track?.artworkUrl ? `<img src="${safe(track.artworkUrl)}" alt="">` : icon("graphic_eq")}</div>`;
const visibleTracks = () => {
    const needle = query.trim().toLocaleLowerCase();
    if (!needle) return tracks;
    return tracks.filter(track => (trackSearchIndex.get(track.id) ?? "").includes(needle));
};

function rebuildTrackSearchIndex(list: Track[]) {
    trackSearchIndex = new Map(list.map(track => [track.id, `${track.title} ${track.artist} ${track.album}`.toLocaleLowerCase()]));
}

function renderMore(remaining: number) {
    if (remaining <= 0) return "";
    const label = settings.language === "ru" ? "Показать ещё" : "Show more";
    return `<button class="load-more" data-action="load-more">${icon("expand_more")} ${safe(label)} · ${remaining}</button>`;
}

function renderShell() {
    const navigation = [
        ["home", "home", "home"], ["library", "library_music", "library"], ["liked", "favorite", "liked"], ["recommendations", "auto_awesome", "recommendations"], ["my-wave", "graphic_eq", "myWave"], ["online", "public", "online"],
    ] as const;
    app.innerHTML = `
      <div class="app-shell">
        <aside class="sidebar">
          <div class="brand"><img src="/assets/caolis-mark.svg" alt=""><div><strong>Caolis</strong><small>${safe(t("personalAudio"))}</small></div></div>
          <div class="nav-label">${safe(t("home"))}</div>
          <nav class="nav-list" aria-label="${safe(t("home"))}">
            ${navigation.map(([view, glyph, key]) => `<button class="nav-button ${activeView === view ? "active" : ""}" data-view="${view}">${icon(glyph)}<span>${safe(t(key as keyof typeof messages.en))}</span></button>`).join("")}
          </nav>
          <div class="nav-label">${safe(t("collection"))}</div>
          <button class="sidebar-action" data-view="library">${icon("queue_music")}<span>${safe(t("playlists"))}</span></button>
          <button class="sidebar-action" data-action="add-folder">${icon("create_new_folder")}<span>${safe(t("addFolder"))}</span></button>
          <div class="sidebar-spacer"></div>
          <button class="nav-button ${activeView === "settings" ? "active" : ""}" data-view="settings">${icon("settings")}<span>${safe(t("settings"))}</span></button>
          <div class="sidebar-note"><strong>${safe(t("localFirst"))}</strong>${safe(t("localText"))}</div>
        </aside>
        <section class="workspace">
          <header class="topbar">
            <label class="search-wrap">${icon("search")}<input id="search" type="search" value="${safe(query)}" placeholder="${safe(t(activeView === "online" ? "searchOnline" : "search"))}" autocomplete="off"></label>
            <span class="topbar-spacer"></span>
            <button class="quiet-button" data-action="mini" title="${safe(t("hideMini"))}">${icon("picture_in_picture_alt")}</button>
            <button class="quiet-button" data-view="settings" title="${safe(t("settings"))}">${icon("settings")}</button>
            <div class="avatar" title="${safe(t("noAccount"))}">C</div>
          </header>
          <div class="scroll-area"><main class="content" id="content"></main></div>
        </section>
      </div>
      ${renderPlayerBar()}
      <audio id="audio" class="hidden-audio"></audio>
      <div id="toast" class="toast" role="status" hidden></div>`;
    renderView();
    if (!isMini && localStorage.getItem("caolis:onboarding:complete") !== "1") {
        app.insertAdjacentHTML("beforeend", renderOnboarding());
    }
    if (activeView === "settings") void refreshAudioOutputs();
}

function renderPlayerBar() {
    return `<footer class="playerbar">
      <div class="now-playing"><button class="now-art-button" data-action="fullscreen-player" aria-label="${safe(t("myWave"))}">${cover(currentTrack, "now-cover")}</button><div class="now-copy" data-action="fullscreen-player"><div class="now-title">${safe(currentTrack?.title ?? t("noTrack"))}</div><div class="now-artist">${safe(currentTrack?.artist || t("clickToPlay"))}</div></div><button class="like-button ${currentTrack?.liked ? "liked" : ""}" data-action="like-current" aria-label="${safe(t("like"))}">${icon(currentTrack?.liked ? "favorite" : "favorite_border")}</button></div>
      <div class="player-controls"><div class="control-row">
        <button class="icon-button" data-action="shuffle" title="${safe(t("shuffle"))}">${icon("shuffle")}</button>
        <button class="icon-button" data-action="previous" title="${safe(t("previous"))}">${icon("skip_previous")}</button>
        <button class="icon-button primary-play" data-action="toggle-play" title="${safe(t("playPause"))}">${icon(playerState.isPlaying ? "pause" : "play_arrow")}</button>
        <button class="icon-button" data-action="next" title="${safe(t("next"))}">${icon("skip_next")}</button>
        <button class="icon-button ${playerState.repeat ? "active" : ""}" data-action="repeat" title="${safe(t("repeat"))}">${icon("repeat")}</button>
      </div><div class="progress-row"><span id="current-time">0:00</span><input id="seek" type="range" min="0" max="1000" value="0" aria-label="${safe(t("seek"))}"><span id="total-time">${duration(currentTrack?.durationSeconds ?? 0)}</span></div></div>
      <div class="player-extra"><button class="icon-button" data-action="mini" title="${safe(t("miniPlayer"))}">${icon("picture_in_picture_alt")}</button><div class="volume-wrap">${icon("volume_up")}<input id="volume" type="range" min="0" max="1" step="0.01" value="${playerState.volume}" aria-label="${safe(t("volume"))}"></div></div>
    </footer>`;
}

function renderView() {
    const content = document.querySelector<HTMLDivElement>("#content");
    if (!content) return;
    if (activeView === "settings") { content.innerHTML = renderSettings(); return; }
    const matches = visibleTracks();
    if (activeView === "home") {
        content.innerHTML = `<p class="greeting">${safe(t("greeting"))}</p><h1 class="page-title">${safe(t("homeTitle"))}</h1>
          <section class="hero"><div class="hero-copy"><span class="eyebrow">${icon("graphic_eq")}${safe(t("noAccount"))}</span><h2>${settings.language === "ru" ? "Твоя музыка — твоя орбита." : "Make room for music that moves you."}</h2><p>${safe(t("homeText"))}</p><button class="button-primary" data-action="add-folder">${icon("add")} ${safe(t("addFirst"))}</button></div></section>
          ${tracks.length ? `<div class="section-head"><div><h2>${safe(t("recent"))}</h2><p>${safe(t("recentHint"))}</p></div><button class="text-action" data-view="library">${safe(t("allTracks"))}</button></div>${renderGrid(matches.slice(0, 8))}<div class="section-head"><div><h2>${safe(t("recs"))}</h2><p>${safe(t("recsHint"))}</p></div></div>${renderGrid(recommendations.slice(0, 6))}` : renderEmpty(t("emptyLibrary"), t("emptyLibraryText"), "library_music", undefined, "home-empty")}`;
        return;
    }
    if (activeView === "liked") {
        const liked = matches.filter(track => track.liked);
        content.innerHTML = `<p class="greeting">${safe(t("collection"))}</p><h1 class="page-title">${safe(t("liked"))}</h1>${liked.length ? renderList(liked) : renderEmpty(t("noLikes"), t("noLikesText"), "favorite", "add-folder")}`;
        return;
    }
    if (activeView === "recommendations") {
        content.innerHTML = `<p class="greeting">${safe(t("greeting"))}</p><h1 class="page-title">${safe(t("recommendations"))}</h1>${recommendations.length ? renderGrid(recommendations) : renderEmpty(t("recs"), t("recsHint"), "auto_awesome", "add-folder")}`;
        return;
    }
    if (activeView === "my-wave") {
        const wave = recommendations.length ? recommendations : tracks;
        content.innerHTML = `<section class="wave-page"><p class="greeting">${safe(t("greeting"))}</p><div class="wave-heading"><div><h1 class="page-title">${safe(t("myWave"))}</h1><p>${safe(t("waveHint"))}</p></div><button class="button-primary" data-action="play-wave" ${wave.length ? "" : "disabled"}>${icon("play_arrow")} ${safe(t("playWave"))}</button></div><div class="wave-visual" aria-hidden="true">${Array.from({length: 56}, (_, i) => `<i style="--i:${i};--h:${18 + ((i * 37 + 13) % 70)}%"></i>`).join("")}</div>${wave.length ? renderList(wave) : renderEmpty(t("emptyLibrary"), t("emptyLibraryText"), "graphic_eq", "add-folder")}</section>`;
        return;
    }
    if (activeView === "full-player") {
        content.innerHTML = `<section class="full-player"><button class="button-quiet" data-action="close-fullscreen">${icon("close")} ${safe(t("close"))}</button><div class="wave-visual large" aria-hidden="true">${Array.from({length: 72}, (_, i) => `<i style="--i:${i};--h:${14 + ((i * 29 + 7) % 78)}%"></i>`).join("")}</div>${cover(currentTrack, "full-cover")}<div class="full-track"><h1>${safe(currentTrack?.title ?? t("noTrack"))}</h1><p>${safe(currentTrack?.artist ?? "")}</p></div><button class="button-secondary lyrics-trigger" data-action="lyrics">${icon("lyrics")} ${safe(t("lyrics"))}</button><div class="full-controls"><button data-action="previous" aria-label="${safe(t("previous"))}">${icon("skip_previous")}</button><button class="primary-play" data-action="toggle-play" aria-label="${safe(t("playPause"))}">${icon(playerState.isPlaying ? "pause" : "play_arrow")}</button><button data-action="next" aria-label="${safe(t("next"))}">${icon("skip_next")}</button></div></section>`;
        return;
    }
    if (activeView === "online") {
        content.innerHTML = `<p class="greeting">${safe(t("onlineTitle"))}</p><h1 class="page-title">${safe(t("onlineTitle"))}</h1><p class="online-hint">${safe(t("onlineHint"))}</p>${onlineTracks.length ? renderGrid(onlineTracks) : renderEmpty(t("onlineTitle"), query.length >= 2 && onlineSearchLoading ? t("onlineLoading") : query.length >= 2 ? t("onlineNoResults") : t("onlineEmpty"), "public")}`;
        return;
    }
    if (activeView === "queue") {
        content.innerHTML = `<p class="greeting">${safe(t("nowPlaying"))}</p><h1 class="page-title">${safe(t("queue"))}</h1>${playerState.queue?.length ? renderList(playerState.queue) : renderEmpty(t("queue"), t("emptyLibraryText"), "queue_music")}`;
        return;
    }
    content.innerHTML = `<p class="greeting">${safe(t("collection"))}</p><h1 class="page-title">${safe(t("library"))}</h1>${matches.length ? renderList(matches) : tracks.length ? renderEmpty(t("noMatches"), t("noMatchesText"), "search_off") : renderEmpty(t("emptyLibrary"), t("emptyLibraryText"), "library_music", "add-folder")}`;
}

function renderGrid(list: Track[]) {
    const shown = list.slice(0, visibleLimit);
    return `<div class="track-grid">${shown.map(track => `<article class="track-card" data-play="${safe(track.id)}" title="${safe(t("clickToPlay"))}">${cover(track)}<div class="track-title">${safe(track.title)}</div><p class="track-artist">${safe(track.artist || t("unknownArtist"))}</p>${track.source === "Internet Archive" && track.pageUrl ? `<div class="track-attribution"><a class="track-source" href="${safe(track.pageUrl)}" target="_blank" rel="noreferrer">${safe(t("onlineSource"))}${icon("open_in_new")}</a>${track.licenseUrl ? `<a class="license-source" href="${safe(track.licenseUrl)}" target="_blank" rel="noreferrer">${safe(t("trackLicense"))}</a>` : ""}</div>` : ""}<button class="cover-play" data-play="${safe(track.id)}" aria-label="${safe(t("playPause"))}: ${safe(track.title)}">${icon("play_arrow")}</button></article>`).join("")}</div>${renderMore(list.length - shown.length)}`;
}

function renderList(list: Track[]) {
    const shown = list.slice(0, visibleLimit);
    return `<div class="track-list">${shown.map(track => `<div class="track-row ${playerState.currentId === track.id ? "playing" : ""}" data-play="${safe(track.id)}"><div class="row-cover">${track.artworkUrl ? `<img src="${safe(track.artworkUrl)}" alt="">` : icon("music_note")}</div><div class="row-title">${safe(track.title)}</div><div class="row-album">${safe(track.artist || t("unknownArtist"))}</div><span class="row-duration">${duration(track.durationSeconds)}</span><button class="like-button ${track.liked ? "liked" : ""}" data-like="${safe(track.id)}" aria-label="${safe(t("like"))}">${icon(track.liked ? "favorite" : "favorite_border")}</button></div>`).join("")}</div>${renderMore(list.length - shown.length)}`;
}

function renderEmpty(title: string, description: string, glyph: string, action?: string, className = "") {
    return `<section class="empty-state ${className}"><div class="empty-icon">${icon(glyph)}</div><h2>${safe(title)}</h2><p>${safe(description)}</p>${action ? `<button class="button-primary" data-action="${action}">${icon("add")} ${safe(t("browse"))}</button>` : ""}</section>`;
}

function renderSettings() {
    return `<p class="greeting">${safe(t("localFirst"))}</p><h1 class="page-title">${safe(t("settings"))}</h1><div class="settings-grid">
      <section class="settings-card"><h3>${safe(t("appearance"))}</h3><p>${safe(t("appearanceText"))}</p><div class="setting-row"><label>${safe(t("language"))}</label><select id="language"><option value="en" ${settings.language === "en" ? "selected" : ""}>${safe(t("english"))}</option><option value="ru" ${settings.language === "ru" ? "selected" : ""}>${safe(t("russian"))}</option></select></div><div class="setting-row"><label for="theme">${safe(t("theme"))}</label><select id="theme"><option value="dark-lime" ${settings.theme === "dark-lime" ? "selected" : ""}>${safe(t("darkLime"))}</option><option value="dark-ocean" ${settings.theme === "dark-ocean" ? "selected" : ""}>${safe(t("darkOcean"))}</option><option value="dark-violet" ${settings.theme === "dark-violet" ? "selected" : ""}>${safe(t("darkViolet"))}</option><option value="dark-amber" ${settings.theme === "dark-amber" ? "selected" : ""}>${safe(t("darkAmber"))}</option></select></div></section>
      <section class="settings-card"><h3>${safe(t("profileTitle"))}</h3><p>${safe(t("profileHelp"))}</p><div class="setting-row"><label for="profile-name">${safe(t("profileName"))}</label><input id="profile-name" maxlength="48" value="${safe(settings.profileName ?? "")}" placeholder="Caolis"></div><button class="button-secondary" data-action="save-profile">${icon("check")} ${safe(t("saveProfile"))}</button><button class="button-primary" data-action="profile-qr" ${settings.profileName?.trim() ? "" : "disabled"}>${icon("qr_code_2")} ${safe(t("showProfileQr"))}</button></section>
      <section class="settings-card"><h3>${safe(t("audioOutput"))}</h3><p>${safe(t("audioOutputHelp"))}</p><div class="setting-row"><label for="audio-output">${safe(t("audioOutput"))}</label><select id="audio-output"><option value="">${safe(t("systemDefault"))}</option></select></div><p id="audio-output-status" class="setting-note" aria-live="polite"></p></section>
      <section class="settings-card"><h3>${safe(t("playback"))}</h3><p>${safe(t("playbackText"))}</p><div class="setting-row"><label>${safe(t("autoplay"))}</label><input class="switch" type="checkbox" data-pref="autoplay" ${settings.autoplay ? "checked" : ""}></div><div class="setting-row"><label>${safe(t("hideTray"))}</label><input class="switch" type="checkbox" data-pref="hideToTrayOnClose" ${settings.hideToTrayOnClose ? "checked" : ""}></div><div class="setting-row"><label>${safe(t("keepRecs"))}</label><input class="switch" type="checkbox" data-pref="keepRecommendationsInTray" ${settings.keepRecommendationsInTray ? "checked" : ""}></div></section>
      <section class="settings-card"><h3>${safe(t("folders"))}</h3><p>${safe(t("foldersText"))}</p><div class="folder-list">${settings.musicFolders.length ? settings.musicFolders.map(folder => `<div class="folder-chip">${icon("folder_open")}<span title="${safe(folder)}">${safe(folder)}</span><button data-remove-folder="${safe(folder)}" aria-label="${safe(t("remove"))}">${icon("close")}</button></div>`).join("") : `<div class="folder-chip">${icon("folder_off")}<span>${safe(t("emptyLibrary"))}</span></div>`}</div><button class="button-secondary" data-action="add-folder">${icon("add")} ${safe(t("addAnother"))}</button></section>
      <section class="settings-card"><h3>${safe(t("quickActions"))}</h3><p>${safe(t("quickActionsText"))}</p>${[["like", "favorite"],["queue", "queue_music"],["open-app", "open_in_new"],["settings", "settings"],["previous", "skip_previous"],["next", "skip_next"],["shuffle", "shuffle"]].map(([key, glyph]) => `<div class="setting-row"><label>${icon(glyph)} ${safe(t((key === "open-app" ? "openQuickAction" : key) as keyof typeof messages.en))}</label><input class="switch" type="checkbox" data-quick="${key}" ${settings.quickActions.includes(key) ? "checked" : ""}></div>`).join("")}</section>
    </div>`;
}

async function showProfileQr() {
    try {
        const bundle = await AppService.ExportProfileBundle();
        const code = String(crypto.getRandomValues(new Uint32Array(1))[0] % 100_000_000).padStart(8, "0");
        const salt = crypto.getRandomValues(new Uint8Array(16));
        const wrapNonce = crypto.getRandomValues(new Uint8Array(12));
        const dataNonce = crypto.getRandomValues(new Uint8Array(12));
        const material = await crypto.subtle.importKey("raw", new TextEncoder().encode(code), "PBKDF2", false, ["deriveKey"]);
        const wrappingKey = await crypto.subtle.deriveKey({ name: "PBKDF2", salt, iterations: 600_000, hash: "SHA-256" }, material, { name: "AES-GCM", length: 256 }, false, ["encrypt"]);
        const dataKeyBytes = crypto.getRandomValues(new Uint8Array(32));
        const dataKey = await crypto.subtle.importKey("raw", dataKeyBytes, { name: "AES-GCM" }, false, ["encrypt"]);
        const compressed = new Uint8Array(await new Response(new Blob([bundle]).stream().pipeThrough(new CompressionStream("deflate"))).arrayBuffer());
        const encrypted = new Uint8Array(await crypto.subtle.encrypt({ name: "AES-GCM", iv: dataNonce }, dataKey, compressed));
        const wrappedKey = new Uint8Array(await crypto.subtle.encrypt({ name: "AES-GCM", iv: wrapNonce }, wrappingKey, dataKeyBytes));
        dataKeyBytes.fill(0);
        const packed = new Uint8Array(salt.length + wrapNonce.length + dataNonce.length + wrappedKey.length + encrypted.length);
        packed.set(salt);
        packed.set(wrapNonce, 16);
        packed.set(dataNonce, 28);
        packed.set(wrappedKey, 40);
        packed.set(encrypted, 88);
        const payload = `caolis-profile:v2:${toBase64Url(packed)}`;
        const dataUrl = await toDataURL(payload, { errorCorrectionLevel: "M", margin: 2, width: 360, color: { dark: "#10130d", light: "#f4f8ec" } });
        const modal = document.createElement("div");
        modal.className = "intro-backdrop profile-qr-backdrop";
        modal.innerHTML = `<section class="intro-card profile-qr-card" role="dialog" aria-modal="true"><div class="intro-step">CAOLIS  ·  PROFILE</div><h2>${safe(t("showProfileQr"))}</h2><p>${safe(t("scanOnPhone"))}</p><img class="profile-qr" src="${dataUrl}" alt="${safe(t("showProfileQr"))}"><p class="pairing-code"><strong>${safe(t("pairCode"))}: ${code}</strong></p><button class="button-primary" data-close-qr>${icon("close")} ${safe(t("close"))}</button></section>`;
        modal.addEventListener("click", event => {
            if ((event.target as HTMLElement).closest("[data-close-qr]") || event.target === modal) modal.remove();
        });
        app.appendChild(modal);
    } catch (error) {
        console.error("Could not create profile QR", error);
        showToast(t("qrError"));
    }
}

type LyricsRecord = { plainLyrics?: string; syncedLyrics?: string; trackName?: string; artistName?: string };

async function showLyrics() {
    if (!currentTrack) return;
    let lyricsTicker: number | undefined;
    const modal = document.createElement("div");
    const close = () => { if (lyricsTicker !== undefined) window.clearInterval(lyricsTicker); modal.remove(); };
    modal.className = "intro-backdrop lyrics-backdrop";
    modal.innerHTML = `<section class="intro-card lyrics-card" role="dialog" aria-modal="true"><div class="intro-step">LRCLIB</div><h2>${safe(t("lyrics"))}</h2><p>${safe(currentTrack.title)} · ${safe(currentTrack.artist)}</p><div class="lyrics-content">${safe(t("lyricsLoading"))}</div><button class="button-primary" data-close-lyrics>${icon("close")} ${safe(t("close"))}</button></section>`;
    modal.addEventListener("click", event => {
        if ((event.target as HTMLElement).closest("[data-close-lyrics]") || event.target === modal) close();
    });
    app.appendChild(modal);
    try {
        const parameters = new URLSearchParams({ track_name: currentTrack.title, artist_name: currentTrack.artist });
        if (currentTrack.album) parameters.set("album_name", currentTrack.album);
        if (currentTrack.durationSeconds > 0) parameters.set("duration", String(currentTrack.durationSeconds));
        const response = await fetch(`https://lrclib.net/api/get?${parameters}`, { headers: { Accept: "application/json" } });
        let record: LyricsRecord | null = response.ok ? await response.json() as LyricsRecord : null;
        if (!response.ok && response.status !== 404) throw new Error(`LRCLIB HTTP ${response.status}`);
        if (!record) {
            const search = new URLSearchParams({ q: `${currentTrack.artist} ${currentTrack.title}` });
            const fallback = await fetch(`https://lrclib.net/api/search?${search}`, { headers: { Accept: "application/json" } });
            if (!fallback.ok) throw new Error(`LRCLIB search HTTP ${fallback.status}`);
            const candidates = await fallback.json() as Array<LyricsRecord>;
            const normalize = (value: string | undefined) => (value ?? "").toLocaleLowerCase().replace(/[^a-z0-9а-яё]/gi, "");
            const title = normalize(currentTrack.title);
            const artist = normalize(currentTrack.artist);
            record = candidates.find(item => {
                const candidateTitle = normalize(item.trackName);
                const candidateArtist = normalize(item.artistName);
                return (candidateTitle === title || candidateTitle.includes(title) || title.includes(candidateTitle)) &&
                    (!artist || candidateArtist === artist || candidateArtist.includes(artist) || artist.includes(candidateArtist));
            }) ?? null;
        }
        if (!modal.isConnected) return;
        const lyrics = record?.syncedLyrics || record?.plainLyrics || "";
        const body = modal.querySelector<HTMLElement>(".lyrics-content");
        const timedLines = lyrics.split(/\r?\n/).flatMap(line => {
            const stamps: RegExpExecArray[] = [];
            const pattern = /\[(\d+):(\d{2})(?:\.(\d{2,3}))?\]/g;
            let stamp: RegExpExecArray | null;
            while ((stamp = pattern.exec(line)) !== null) stamps.push(stamp);
            const content = line.replace(/\[\d+:\d{2}(?:\.\d{2,3})?\]/g, "").trim();
            return stamps.map(stamp => ({ at: Number(stamp[1]) * 60_000 + Number(stamp[2]) * 1_000 + Number(`0.${stamp[3] ?? "0"}`) * 1_000, text: content }));
        }).filter(line => line.text).sort((a, b) => a.at - b.at);
        if (body) {
            if (timedLines.length) {
                body.innerHTML = timedLines.map((line, index) => `<div class="lyrics-line" data-lyric-index="${index}" data-lyric-ms="${line.at}">${safe(line.text)}</div>`).join("");
                let activeIndex = -1;
                const syncLyrics = () => {
                    let nextIndex = -1;
                    for (let index = 0; index < timedLines.length && timedLines[index].at <= audio.currentTime * 1_000; index++) nextIndex = index;
                    if (nextIndex === activeIndex) return;
                    activeIndex = nextIndex;
                    body.querySelectorAll(".lyrics-line.active").forEach(line => line.classList.remove("active"));
                    const active = body.querySelector<HTMLElement>(`[data-lyric-index="${nextIndex}"]`);
                    active?.classList.add("active");
                    active?.scrollIntoView({ block: "center", behavior: "smooth" });
                };
                syncLyrics();
                lyricsTicker = window.setInterval(syncLyrics, 150);
            } else body.innerHTML = lyrics ? `<pre>${safe(lyrics.replace(/\r/g, ""))}</pre>` : safe(t("lyricsUnavailable"));
        }
        void AppService.WriteLog("INFO", `LRCLIB lyrics ${lyrics ? "loaded" : "empty"} for track ${currentTrack.id}`);
    } catch (error) {
        if (!modal.isConnected) return;
        const body = modal.querySelector<HTMLElement>(".lyrics-content");
        if (body) body.textContent = t("lyricsUnavailable");
        void AppService.WriteLog("WARN", `LRCLIB request failed: ${String(error)}`);
    }
}

function toBase64Url(bytes: Uint8Array): string {
    let binary = "";
    for (let offset = 0; offset < bytes.length; offset += 0x8000) {
        const chunk = bytes.subarray(offset, offset + 0x8000);
        for (let index = 0; index < chunk.length; index++) binary += String.fromCharCode(chunk[index]);
    }
    return btoa(binary).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/g, "");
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

async function refreshAudioOutputs() {
    const select = document.querySelector<HTMLSelectElement>("#audio-output");
    const status = document.querySelector<HTMLParagraphElement>("#audio-output-status");
    const sinkAudio = audio as HTMLAudioElement & { setSinkId?: (sinkId: string) => Promise<void> };
    if (!navigator.mediaDevices?.enumerateDevices) {
        if (select) select.disabled = true;
        if (status) status.textContent = t("outputUnsupported");
        return;
    }
    try {
        const devices = (await navigator.mediaDevices.enumerateDevices()).filter(device => device.kind === "audiooutput" && device.deviceId !== "default" && device.deviceId !== "communications");
        const preferred = localStorage.getItem("caolis:audio-output") ?? "";
        const available = devices.some(device => device.deviceId === preferred);
        const selected = available ? preferred : "";
        if (select) {
            select.innerHTML = `<option value="">${safe(t("systemDefault"))}</option>${devices.map(device => `<option value="${safe(device.deviceId)}">${safe(device.label || t("unnamedOutput"))}</option>`).join("")}`;
            select.value = selected;
            select.disabled = typeof sinkAudio.setSinkId !== "function";
        }
        if (sinkAudio.setSinkId) await sinkAudio.setSinkId(selected);
        if (status) status.textContent = !sinkAudio.setSinkId ? t("outputUnsupported") : preferred && !available ? t("outputDisconnected") : "";
    } catch (error) {
        console.warn("Audio output discovery failed", error);
        if (select) select.disabled = true;
        if (status) status.textContent = t("outputUnsupported");
    }
}

async function selectAudioOutput(deviceId: string) {
    const sinkAudio = audio as HTMLAudioElement & { setSinkId?: (sinkId: string) => Promise<void> };
    if (!sinkAudio.setSinkId) {
        showToast(t("outputUnsupported"));
        return;
    }
    try {
        await sinkAudio.setSinkId(deviceId);
        localStorage.setItem("caolis:audio-output", deviceId);
        const status = document.querySelector<HTMLParagraphElement>("#audio-output-status");
        if (status) status.textContent = t("outputChanged");
    } catch (error) {
        console.error("Could not change audio output", error);
        showToast(t("outputUnavailable"));
        await refreshAudioOutputs();
    }
}

async function setCurrent(track: Track, autoplay = true) {
    currentTrack = track;
    if (!isMini && audioTrackID !== track.id && loadingTrackID !== track.id) {
        const sequence = ++audioLoadSequence;
        loadingTrackID = track.id;
        audioTrackID = "";
        audio.pause();
        audio.removeAttribute("src");
        audio.load();
        try {
            const source = track.streamUrl || await AppService.MediaURL(track.id);
            if (sequence !== audioLoadSequence || currentTrack?.id !== track.id) return;
            audio.src = source;
            audioTrackID = track.id;
            audio.load();
            if (playerState.isPlaying && autoplay) void audio.play().catch(() => showToast(t("clickToPlay")));
        } catch (error) {
            if (sequence === audioLoadSequence) console.error("Could not load track", error);
        } finally {
            if (sequence === audioLoadSequence) loadingTrackID = "";
        }
    }
    renderPlayer();
    renderView();
}

function renderPlayer() {
    const existing = document.querySelector(".playerbar");
    if (existing) existing.outerHTML = renderPlayerBar();
    if (isMini) renderMini();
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
    app.innerHTML = `<main class="mini-shell"><section class="mini-card"><div class="mini-drag-handle">${cover(currentTrack, "mini-cover")}<div class="mini-meta"><h1>${safe(currentTrack?.title ?? t("noTrack"))}</h1><p>${safe(currentTrack?.artist || t("clickToPlay"))}</p></div></div><div class="mini-actions">${actions}<button class="icon-button primary-play" data-action="toggle-play" title="${safe(t("playPause"))}">${icon(playerState.isPlaying ? "pause" : "play_arrow")}</button></div></section><div class="mini-bottom"><span class="mini-drag-handle">${safe(t("nowPlaying"))}</span><span><button data-action="hide-mini" aria-label="${safe(t("hideMini"))}" style="--wails-draggable: no-drag">${icon("close")}</button></span></div></main>`;
}

async function playTrack(id: string) {
    try { await AppService.PlayFromLibrary(id); }
    catch { showToast(genericError("playback")); }
}

async function handleAction(action: string, target?: HTMLElement) {
    if (action === "load-more") {
        visibleLimit += 120;
        renderView();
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
        const wave = recommendations.length ? recommendations : tracks;
        if (!wave.length) return;
        try { playerState.repeat = true; await AppService.SetPlaybackOptions(true, playerState.shuffle); await AppService.PlayWave(wave.map(track => track.id)); }
        catch { showToast(genericError("playback")); }
    } else if (action === "fullscreen-player") {
        activeView = "full-player"; renderShell();
    } else if (action === "close-fullscreen") {
        activeView = "my-wave"; renderShell();
    } else if (action === "lyrics") {
        void showLyrics();
    } else if (action === "add-folder") {
        try { const folder = await AppService.SelectMusicFolder(settings.language); if (folder) showToast(t("folderAdded")); }
        catch { showToast(genericError("folder")); }
    } else if (action === "toggle-play") {
        const isPlaying = await AppService.TogglePlayback();
        playerState.isPlaying = isPlaying;
        if (!isMini) {
            if (isPlaying && currentTrack && audioTrackID !== currentTrack.id) void setCurrent(currentTrack, true);
            else if (isPlaying && audioTrackID === currentTrack?.id && audio.paused) void audio.play().catch(() => showToast(t("clickToPlay")));
            else audio.pause();
        }
        renderPlayer();
    } else if (action === "next") {
        try { await AppService.NextTrack(); } catch { showToast(genericError("playback")); }
    } else if (action === "previous") {
        try { await AppService.PreviousTrack(); } catch { showToast(genericError("playback")); }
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
        tracks = tracks.map(track => track.id === id ? { ...track, liked } : track);
        onlineTracks = onlineTracks.map(track => track.id === id ? { ...track, liked } : track);
        if (currentTrack?.id === id) currentTrack = { ...currentTrack, liked };
        if (isMini) renderMini();
        else renderShell();
    } catch { showToast(genericError("action")); }
}

function bindEvents() {
    app.addEventListener("error", event => {
        const image = event.target as HTMLImageElement;
        if (!(image instanceof HTMLImageElement) || !image.matches(".cover img, .now-cover img, .row-cover img, .mini-cover img")) return;
        const parent = image.parentElement;
        image.remove();
        if (parent) parent.innerHTML = icon("graphic_eq");
    }, true);
    app.addEventListener("click", async event => {
        if ((event.target as HTMLElement).closest("a")) return;
        const target = (event.target as HTMLElement).closest<HTMLElement>("[data-action],[data-view],[data-play],[data-like],[data-remove-folder],[data-intro]");
        if (!target) return;
        if (target.dataset.intro) {
            if (target.dataset.intro === "skip" || introStep === 2) finishOnboarding();
            else { introStep += 1; const overlay = document.querySelector(".intro-backdrop"); if (overlay) overlay.outerHTML = renderOnboarding(); }
            return;
        }
        if (target.dataset.play) { await playTrack(target.dataset.play); return; }
        if (target.dataset.like) { await toggleLike(target.dataset.like); return; }
        if (target.dataset.removeFolder) {
            try { await AppService.RemoveMusicFolder(target.dataset.removeFolder); showToast(t("folderRemoved")); }
            catch { showToast(genericError("folder")); }
            return;
        }
        if (target.dataset.view) {
            activeView = target.dataset.view;
            renderShell();
            if (activeView === "online" && query.trim().length >= 2) void searchOnline(query);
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
            settings.quickActions = checked ? [...settings.quickActions, action] : settings.quickActions.filter(item => item !== action);
            await AppService.UpdateQuickActions(settings.quickActions);
        } else if (target.id === "volume") {
            const value = Number(target.value);
            audio.volume = value;
            await AppService.SetVolume(value);
        }
    });
    app.addEventListener("input", event => {
        const target = event.target as HTMLInputElement;
        if (target.id === "search") {
            query = target.value;
            visibleLimit = 120;
            if (activeView === "online") {
                window.clearTimeout(onlineSearchTimer);
                onlineSearchTimer = window.setTimeout(() => { void searchOnline(query); }, 300);
            }
            else renderView();
        }
        if (target.id === "volume") audio.volume = Number(target.value);
        if (target.id === "seek" && audio.duration) audio.currentTime = (Number(target.value) / 1000) * audio.duration;
    });
    audio.addEventListener("timeupdate", () => {
        const seek = document.querySelector<HTMLInputElement>("#seek");
        if (seek && audio.duration) seek.value = String(Math.round(audio.currentTime / audio.duration * 1000));
        const current = document.querySelector("#current-time");
        if (current) current.textContent = duration(audio.currentTime);
    });
    audio.addEventListener("loadedmetadata", () => {
        const total = document.querySelector("#total-time");
        if (total) total.textContent = duration(audio.duration);
    });
    audio.addEventListener("ended", async () => {
        try {
            if (settings.autoplay) await AppService.AutoNextTrack();
            else await AppService.TogglePlayback();
        } catch { playerState.isPlaying = false; renderPlayer(); }
    });
    navigator.mediaDevices?.addEventListener?.("devicechange", () => { void refreshAudioOutputs(); });

    Events.On("library:updated", event => { tracks = event.data as Track[]; rebuildTrackSearchIndex(tracks); visibleLimit = 120; void refreshRecommendations(); renderView(); });
    Events.On("library:error", () => showToast(t("scanError")));
    Events.On("player:track", event => { void setCurrent(event.data as Track); });
    Events.On("player:state", event => {
        playerState = event.data as PlayerState;
        if (!isMini) {
            audio.volume = playerState.volume;
            if (playerState.isPlaying && currentTrack && audioTrackID === currentTrack.id && audio.paused) void audio.play().catch(() => undefined);
            else audio.pause();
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
    onlineSearchLoading = false;
    if (term.trim().length < 2) {
        onlineTracks = [];
        renderView();
        return;
    }
    onlineSearchLoading = true;
    onlineTracks = [];
    renderView();
    try {
        const found = await AppService.SearchOnline(term);
        if (sequence !== onlineSearchSequence) return;
        onlineSearchLoading = false;
        onlineTracks = found ?? [];
        renderView();
    } catch (error) {
        if (sequence === onlineSearchSequence) {
            onlineSearchLoading = false;
            showToast(genericError("online"));
            renderView();
        }
    }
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
        rebuildTrackSearchIndex(tracks);
        const savedPlayerState = await AppService.GetPlayerState();
        playerState = { ...savedPlayerState, queue: savedPlayerState.queue ?? [] };
        audio.volume = playerState.volume;
        currentTrack = tracks.find(track => track.id === playerState.currentId) ?? null;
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


