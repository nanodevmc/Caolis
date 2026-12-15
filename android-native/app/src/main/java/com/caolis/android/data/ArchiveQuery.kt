package com.caolis.android.data

object ArchiveQuery {
    fun build(text: String): String? {
        val terms = text.trim().take(120)
            .split(Regex("[^\\p{L}\\p{N}]+"))
            .filter(String::isNotBlank)
            .take(8)
        if (terms.isEmpty()) return null
        val luceneTerms = terms.joinToString(" AND ") { term -> "text:\"${term.replace("\"", "") }\"" }
        return "mediatype:audio AND format:MP3 AND licenseurl:*creativecommons.org* AND ($luceneTerms)"
    }
}
