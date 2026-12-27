package com.caolis.android.playback

import android.net.Uri
import com.caolis.core.Core
import java.io.IOException

internal object ZaycevStream {
    private val trackUri = Regex("""zaycev://track/([0-9]{1,16})""")

    fun resolve(uri: Uri): Uri {
        if (uri.scheme != "zaycev") return uri
        val id = trackUri.matchEntire(uri.toString())?.groupValues?.get(1)
            ?: throw IOException("Invalid Zaycev track URI")
        val address = Core.resolveZaycevStream(id)
        if (address.isBlank()) throw IOException("Zaycev playback is unavailable")
        return Uri.parse(address)
    }
}
