package localize

func init() {
	for k, v := range map[string][2]string{
		"likeArtist":        {"Like artist", "\u041b\u0430\u0439\u043a \u0438\u0441\u043f\u043e\u043b\u043d\u0438\u0442\u0435\u043b\u044e"},
		"dislikeArtist":     {"Dislike artist", "\u0414\u0438\u0437\u043b\u0430\u0439\u043a \u0438\u0441\u043f\u043e\u043b\u043d\u0438\u0442\u0435\u043b\u044e"},
		"unlikeArtist":      {"Remove artist like", "\u0421\u043d\u044f\u0442\u044c \u043b\u0430\u0439\u043a"},
		"undoDislikeArtist": {"Remove artist dislike", "\u0421\u043d\u044f\u0442\u044c \u0434\u0438\u0437\u043b\u0430\u0439\u043a"},
	} {
		words[k] = v
	}
}
