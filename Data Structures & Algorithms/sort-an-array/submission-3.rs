impl Solution {
    pub fn sort_array(nums: Vec<i32>) -> Vec<i32> {
        Self::merge_sort(&nums)
    }

    fn merge_sort(a: &[i32]) -> Vec<i32> {
        if a.len() < 2 {
            return a.to_vec();
        }

        let (left, right) = a.split_at(a.len() / 2);
        Self::merge(&Self::merge_sort(left), &Self::merge_sort(right))
    }

    fn merge(left: &[i32], right: &[i32]) -> Vec<i32> {
        let mut out = Vec::with_capacity(left.len() + right.len());
        let (mut i, mut j) = (0, 0);

        while i < left.len() && j < right.len() {
            if right[j] < left[i] {
                out.push(right[j]);
                j += 1;
            } else {
                out.push(left[i]);
                i += 1;
            }
        }

        out.extend_from_slice(&left[i..]);
        out.extend_from_slice(&right[j..]);
        out
    }
}