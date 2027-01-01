package lyrics

import "testing"

func FuzzLyricQuality(f *testing.F) {
	for _, s := range []string{"", "[00:01.00]hello", "one\ntwo\nthree\nfour", "[00:00.00]\n[00:02.30]"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		if len(text) > 1<<16 {
			t.Skip()
		}
		plain := Record{PlainLyrics: text}
		synced := Record{SyncedLyrics: text}
		if lyricLines(plain) < 0 || lyricLines(synced) < 0 {
			t.Fatal("negative line count")
		}
		if lyricQuality(plain) > 50 || lyricQuality(synced) > 100 {
			t.Fatal("quality outside its range")
		}
	})
}
