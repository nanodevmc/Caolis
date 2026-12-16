package com.caolis.android

import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.vectorResource

// Google Material Icons (rounded), Apache 2.0. See licenses/material-design-icons-LICENSE.txt.
internal object CaolisIcons {
    val ThumbDown: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_thumb_down)
    val Album: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_album)
    val Audiotrack: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_audio_track)
    val FolderOpen: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_folder_open)
    val GraphicEq: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_graphic_eq)
    val Language: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_language)
    val LibraryMusic: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_library_music)
    val Pause: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_pause)
    val Public: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_public)
    val Recommend: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_recommend)
    val SkipNext: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_skip_next)
    val SkipPrevious: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_skip_previous)
    val Tune: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_tune)
    val OpenInNew: ImageVector
        @Composable get() = ImageVector.vectorResource(R.drawable.ic_open_in_new)
}
