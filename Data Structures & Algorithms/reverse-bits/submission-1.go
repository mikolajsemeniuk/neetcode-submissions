func reverseBits(n int) int {
    var out uint32
    tmp := uint32(n)
    for i := 0; i < 32; i++ {
        out <<= 1
        out |= tmp & 1
        tmp >>= 1
    }

    return int(out)
}