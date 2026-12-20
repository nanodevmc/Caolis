package artwork

// Usage tracks GDI bitmap use on the UI thread.
type Usage struct {
	clock uint64
	used  map[string]uint64
}

func (u *Usage) Touch(key string) {
	if u.used == nil {
		u.used = make(map[string]uint64)
	}
	u.clock++
	u.used[key] = u.clock
}

func (u *Usage) Oldest() string {
	var key string
	var age uint64
	for k, n := range u.used {
		if key == "" || n < age {
			key, age = k, n
		}
	}
	return key
}

func (u *Usage) Remove(key string) { delete(u.used, key) }
