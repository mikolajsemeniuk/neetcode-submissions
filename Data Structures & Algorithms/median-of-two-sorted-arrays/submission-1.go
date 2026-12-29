func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
    if len(nums1) > len(nums2) {
        nums1, nums2 = nums2, nums1
    }

    n, m := len(nums1), len(nums2)
    low, high := 0, n
    half := (n + m + 1) / 2

    for low <= high {
        i := (low + high) / 2
        j := half - i

        if i < n && nums2[j-1] > nums1[i] {
            low = i + 1
            continue
        }
        if i > 0 && nums1[i-1] > nums2[j] {
            high = i - 1
            continue
        }

        var left int
        if i == 0 {
            left = nums2[j-1]
        } else if j == 0 {
            left = nums1[i-1]
        } else {
            left = max(nums1[i-1], nums2[j-1])
        }

        if (n+m)%2 == 1 {
            return float64(left)
        }

        var right int
        if i == n {
            right = nums2[j]
        } else if j == m {
            right = nums1[i]
        } else {
            right = min(nums1[i], nums2[j])
        }

        return float64(left+right) / 2.0
    }

    return 0.0
}