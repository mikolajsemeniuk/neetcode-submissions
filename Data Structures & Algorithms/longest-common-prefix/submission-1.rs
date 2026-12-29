impl Solution {
    pub fn longest_common_prefix(strs: Vec<String>) -> String {
        let mut iter = strs.into_iter();
        let mut out = iter.next().unwrap_or_default();

        for i in iter {
            let len: usize = out
                .chars()
                .zip(i.chars())
                .take_while(|(a, b)| a == b)
                .map(|(a, _)| a.len_utf8())
                .sum();

            out.truncate(len);
            if out.is_empty() {
                break
            }
        }

        out
    }
}
