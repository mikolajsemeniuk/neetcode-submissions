func multiply(num1 string, num2 string) string {
    if num1 == "0" || num2 == "0" {
        return "0"
    }

    out := make([]int, len(num1)+len(num2))
    for i := len(num1) - 1; i >= 0; i-- {
        for j := len(num2) - 1; j >= 0; j-- {
            s := int(num1[i]-'0')*int(num2[j]-'0') + out[i+j+1]
            out[i+j+1] = s % 10
            out[i+j] += s / 10
        }
    }
    
	b := make([]byte, 0, len(out))
    for i, v := range out {
        if i == 0 && v == 0 {
            continue
        }

        b = append(b, byte(v)+'0')
    }
	
    return string(b)
}