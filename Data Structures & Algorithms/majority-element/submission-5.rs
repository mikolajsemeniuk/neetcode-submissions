use std::collections::HashMap;

impl Solution {
    pub fn majority_element(nums: Vec<i32>) -> i32 {
        let mut freq = 0;
        let mut out = 0;
        for n in nums {
            if freq == 0 {
                freq += 1;
                out = n;
                continue
            }

            if out == n {
                freq += 1;
            } else {
                freq -= 1;
            }
        }

        out 
    }
}
