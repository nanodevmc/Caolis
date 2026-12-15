package com.caolis.android.data

import org.json.JSONArray
import org.json.JSONObject
import java.security.SecureRandom
import java.util.Base64
import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream
import java.util.zip.DeflaterOutputStream
import java.util.zip.InflaterInputStream
import javax.crypto.Cipher
import javax.crypto.SecretKeyFactory
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.PBEKeySpec
import javax.crypto.spec.SecretKeySpec

data class ProfileTransfer(
    val profileName: String,
    val preferredArtists: Set<String>,
    val preferredGenres: Set<String>,
    val artistPlays: Map<String, Int>,
    val genrePlays: Map<String, Int>,
    val languagePlays: Map<String, Int>,
    val audioFeatures: List<Float>,
)

object ProfileTransferCodec {
    private const val PREFIX = "caolis-profile:v1:"
    private const val ENCRYPTED_PREFIX = "caolis-profile:v2:"
    private const val SCHEMA = "caolis-profile/v1"
    private const val MAX_QR_BYTES = 12_000
    private const val PBKDF2_ITERATIONS = 600_000

    data class EncryptedQr(val payload: String, val code: String)

    fun encryptPayload(payload: String): EncryptedQr {
        val code = "%08d".format(SecureRandom().nextInt(100_000_000))
        val salt = ByteArray(16).also(SecureRandom()::nextBytes)
        val wrapNonce = ByteArray(12).also(SecureRandom()::nextBytes)
        val dataNonce = ByteArray(12).also(SecureRandom()::nextBytes)
        val dataKeyBytes = ByteArray(32).also(SecureRandom()::nextBytes)
        val plain = if (payload.startsWith(PREFIX)) Base64.getUrlDecoder().decode(payload.removePrefix(PREFIX)) else payload.toByteArray(Charsets.UTF_8)
        val compressed = ByteArrayOutputStream().also { output -> DeflaterOutputStream(output).use { it.write(plain) } }.toByteArray()
        val dataCipher = Cipher.getInstance("AES/GCM/NoPadding")
        dataCipher.init(Cipher.ENCRYPT_MODE, SecretKeySpec(dataKeyBytes, "AES"), GCMParameterSpec(128, dataNonce))
        val encrypted = dataCipher.doFinal(compressed)
        val wrapCipher = Cipher.getInstance("AES/GCM/NoPadding")
        wrapCipher.init(Cipher.ENCRYPT_MODE, deriveKey(code, salt), GCMParameterSpec(128, wrapNonce))
        val wrappedKey = wrapCipher.doFinal(dataKeyBytes)
        dataKeyBytes.fill(0)
        val bytes = salt + wrapNonce + dataNonce + wrappedKey + encrypted
        return EncryptedQr(ENCRYPTED_PREFIX + Base64.getUrlEncoder().withoutPadding().encodeToString(bytes), code)
    }

    fun encode(profile: ProfileTransfer): String {
        val json = JSONObject()
            .put("schema", SCHEMA)
            .put("profileName", profile.profileName.take(48))
            .put("preferredArtists", JSONArray(profile.preferredArtists.take(64)))
            .put("preferredGenres", JSONArray(profile.preferredGenres.take(64)))
            .put("artistPlays", JSONObject(profile.artistPlays.entries.take(64).associate { it.toPair() }))
            .put("genrePlays", JSONObject(profile.genrePlays.entries.take(64).associate { it.toPair() }))
            .put("languagePlays", JSONObject(profile.languagePlays.entries.take(32).associate { it.toPair() }))
            .put("audioFeatures", JSONArray(profile.audioFeatures.takeIf { it.size == AudioFeatureAnalyzer.FEATURE_COUNT } ?: emptyList<Float>()))
        val bytes = json.toString().toByteArray(Charsets.UTF_8)
        return PREFIX + Base64.getUrlEncoder().withoutPadding().encodeToString(bytes)
    }

    fun decode(value: String, code: String = ""): ProfileTransfer? = runCatching {
        require(value.length <= MAX_QR_BYTES)
        if (value.startsWith(ENCRYPTED_PREFIX)) {
            require(code.matches(Regex("\\d{8}")))
            val packed = Base64.getUrlDecoder().decode(value.removePrefix(ENCRYPTED_PREFIX))
            require(packed.size > 88)
            val salt = packed.copyOfRange(0, 16)
            val wrapNonce = packed.copyOfRange(16, 28)
            val dataNonce = packed.copyOfRange(28, 40)
            val wrappedKey = packed.copyOfRange(40, 88)
            val encrypted = packed.copyOfRange(88, packed.size)
            val wrapCipher = Cipher.getInstance("AES/GCM/NoPadding")
            wrapCipher.init(Cipher.DECRYPT_MODE, deriveKey(code, salt), GCMParameterSpec(128, wrapNonce))
            val dataKey = wrapCipher.doFinal(wrappedKey)
            require(dataKey.size == 32)
            val dataCipher = Cipher.getInstance("AES/GCM/NoPadding")
            dataCipher.init(Cipher.DECRYPT_MODE, SecretKeySpec(dataKey, "AES"), GCMParameterSpec(128, dataNonce))
            val inflated = InflaterInputStream(ByteArrayInputStream(dataCipher.doFinal(encrypted))).use { it.readBytes() }
            dataKey.fill(0)
            val plain = inflated.toString(Charsets.UTF_8)
            return decode(if (plain.startsWith("{")) PREFIX + Base64.getUrlEncoder().withoutPadding().encodeToString(inflated) else plain)
        }
        require(value.startsWith(PREFIX))
        val bytes = Base64.getUrlDecoder().decode(value.removePrefix(PREFIX))
        val json = JSONObject(bytes.toString(Charsets.UTF_8))
        require(json.optString("schema") == SCHEMA)
        ProfileTransfer(
            profileName = json.optString("profileName").take(48),
            preferredArtists = readSet(json.optJSONArray("preferredArtists"), 64),
            preferredGenres = readSet(json.optJSONArray("preferredGenres"), 64),
            artistPlays = readCounts(json.optJSONObject("artistPlays"), 64),
            genrePlays = readCounts(json.optJSONObject("genrePlays"), 64),
            languagePlays = readCounts(json.optJSONObject("languagePlays"), 32),
            audioFeatures = readFeatures(json.optJSONArray("audioFeatures")),
        )
    }.getOrNull()

    private fun deriveKey(code: String, salt: ByteArray): SecretKeySpec {
        val spec = PBEKeySpec(code.toCharArray(), salt, PBKDF2_ITERATIONS, 256)
        val key = SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256").generateSecret(spec).encoded
        spec.clearPassword()
        return SecretKeySpec(key, "AES")
    }

    private fun readSet(array: JSONArray?, max: Int): Set<String> = buildSet {
        if (array == null) return@buildSet
        for (index in 0 until minOf(array.length(), max)) {
            array.optString(index).trim().takeIf { it.isNotEmpty() && it.length <= 100 }?.let(::add)
        }
    }

    private fun readCounts(json: JSONObject?, max: Int): Map<String, Int> {
        if (json == null) return emptyMap()
        val result = mutableMapOf<String, Int>()
        val keys = json.keys()
        while (keys.hasNext() && result.size < max) {
            val originalKey = keys.next().trim()
            val key = originalKey.lowercase()
            val count = json.optInt(originalKey, 0).coerceIn(0, 1_000_000)
            if (key.isNotEmpty() && key.length <= 100 && count > 0) result[key] = count
        }
        return result
    }

    private fun readFeatures(array: JSONArray?): List<Float> {
        if (array == null || array.length() != AudioFeatureAnalyzer.FEATURE_COUNT) return emptyList()
        return List(array.length()) { array.optDouble(it, 0.0).toFloat().coerceIn(0f, 1f) }
    }
}
