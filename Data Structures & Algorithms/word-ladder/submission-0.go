func ladderLength(beginWord string, endWord string, wordList []string) int {
    dict := make(map[string]bool, len(wordList))
    for _, w := range wordList {
        dict[w] = true
    }

    if !dict[endWord] {
        return 0
    }

    queue := []string{beginWord}
    delete(dict, beginWord)

    for steps := 1; len(queue) > 0; steps++ {
        for size := len(queue); size > 0; size-- {
            cur := queue[0]
            queue = queue[1:]
            if cur == endWord {
                return steps
            }

            b := []byte(cur)
            for i := range b {
                orig := b[i]
                for c := byte('a'); c <= 'z'; c++ {
                    if c == orig {
                        continue
                    }

                    b[i] = c
                    next := string(b)
                    if dict[next] {
                        delete(dict, next)
                        queue = append(queue, next)
                    }
                }

                b[i] = orig
            }
        }
    }
	
    return 0
}