package com.caolis.android.data

import android.content.ContentValues
import android.content.Context
import android.database.sqlite.SQLiteDatabase
import android.database.sqlite.SQLiteOpenHelper

class TrackFeatureStore(context: Context) : SQLiteOpenHelper(context, "caolis-audio-features.db", null, 1) {
    override fun onCreate(db: SQLiteDatabase) {
        db.execSQL("CREATE TABLE track_features (track_id TEXT PRIMARY KEY NOT NULL, features TEXT NOT NULL)")
    }

    override fun onUpgrade(db: SQLiteDatabase, oldVersion: Int, newVersion: Int) = Unit

    fun put(trackId: String, features: List<Float>) {
        if (features.size != AudioFeatureAnalyzer.FEATURE_COUNT) return
        val values = ContentValues().apply {
            put("track_id", trackId)
            put("features", features.joinToString(",") { it.toString() })
        }
        writableDatabase.insertWithOnConflict("track_features", null, values, SQLiteDatabase.CONFLICT_REPLACE)
    }

    fun getAll(): Map<String, List<Float>> {
        val result = HashMap<String, List<Float>>()
        readableDatabase.query("track_features", arrayOf("track_id", "features"), null, null, null, null, null).use { cursor ->
            val idColumn = cursor.getColumnIndexOrThrow("track_id")
            val featureColumn = cursor.getColumnIndexOrThrow("features")
            while (cursor.moveToNext()) {
                val values = cursor.getString(featureColumn).split(',').mapNotNull(String::toFloatOrNull)
                if (values.size == AudioFeatureAnalyzer.FEATURE_COUNT) result[cursor.getString(idColumn)] = values
            }
        }
        return result
    }

    fun get(trackId: String): List<Float> {
        readableDatabase.query(
            "track_features", arrayOf("features"), "track_id = ?", arrayOf(trackId),
            null, null, null, "1",
        ).use { cursor ->
            if (!cursor.moveToFirst()) return emptyList()
            val values = cursor.getString(0).split(',').mapNotNull(String::toFloatOrNull)
            return values.takeIf { it.size == AudioFeatureAnalyzer.FEATURE_COUNT }.orEmpty()
        }
    }
}
