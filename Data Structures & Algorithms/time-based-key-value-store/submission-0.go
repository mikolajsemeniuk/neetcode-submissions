type entry struct {
    ts  int
    val string
}

type TimeMap struct {
    store map[string][]entry
}

func Constructor() TimeMap {
    return TimeMap{store: make(map[string][]entry)}
}

func (m *TimeMap) Set(key string, value string, timestamp int) {
    m.store[key] = append(m.store[key], entry{timestamp, value})
}

func (m *TimeMap) Get(key string, timestamp int) string {
    list := m.store[key]

    i := sort.Search(len(list), func(i int) bool {
        return list[i].ts > timestamp
    })

    if i == 0 {
        return ""
    }

    return list[i-1].val
}