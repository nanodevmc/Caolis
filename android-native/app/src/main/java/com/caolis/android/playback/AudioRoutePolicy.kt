package com.caolis.android.playback

import android.media.AudioDeviceInfo
import android.os.Build

internal object AudioRoutePolicy {
    const val SYSTEM = "system"
    data class Route(val id: Int, val headset: Boolean, val sink: Boolean = true)

    fun isHeadset(device: AudioDeviceInfo): Boolean = when (device.type) {
        AudioDeviceInfo.TYPE_WIRED_HEADPHONES,
        AudioDeviceInfo.TYPE_WIRED_HEADSET,
        AudioDeviceInfo.TYPE_BLUETOOTH_A2DP,
        AudioDeviceInfo.TYPE_USB_HEADSET -> true
        else -> Build.VERSION.SDK_INT >= 31 && device.type == AudioDeviceInfo.TYPE_BLE_HEADSET
    }

    fun chooseId(devices: List<Route>, added: List<Route>, activeId: Int?): Int? {
        val headsets = devices.filter { it.sink && it.headset }
        return added.firstOrNull { it.sink && it.headset && headsets.any { device -> device.id == it.id } }?.id
            ?: headsets.firstOrNull { it.id == activeId }?.id
            ?: headsets.firstOrNull()?.id
    }

    fun choose(devices: List<AudioDeviceInfo>, added: List<AudioDeviceInfo>, activeId: Int?): AudioDeviceInfo? {
        fun route(device: AudioDeviceInfo) = Route(device.id, isHeadset(device), device.isSink)
        val id = chooseId(devices.map(::route), added.map(::route), activeId)
        return devices.firstOrNull { it.id == id }
    }
}
