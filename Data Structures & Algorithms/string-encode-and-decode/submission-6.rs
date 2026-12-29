impl Solution {
    pub fn encode(strs: Vec<String>) -> String {
        let mut out = String::new();
        for v in strs {
            out.push_str(&v.len().to_string());
            out.push('#');
            out.push_str(&v);
        }

        out
    }

    pub fn decode(s: String) -> Vec<String> {
        let bytes = s.as_bytes();
        let mut out = Vec::new();
        let mut i = 0;

        while i < bytes.len() {
            let mut j = i;
            while bytes[j] != b'#' {
                j += 1;
            }
            let len: usize = s[i..j].parse().unwrap();
            let start = j + 1;
            let end = start + len;
            out.push(s[start..end].to_string());
            i = end;
        }

        out
    }
}
