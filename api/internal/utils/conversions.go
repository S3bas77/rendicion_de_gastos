package utils

import (
    "strings"
)


func StringToMap(input string) map[string]string {
    result := make(map[string]string)
    pairs := strings.Split(input, ",")
    for _, p := range pairs {
        kv := strings.SplitN(p, "=", 2)
        if len(kv) == 2 {
            key := strings.TrimSpace(kv[0])
            val := strings.TrimSpace(kv[1])
            result[key] = val
        }
    }
    return result
}


func MapToString(m map[string]string) string {
    var pairs []string
    for k, v := range m {
        pairs = append(pairs, k+"="+v)
    }
    return strings.Join(pairs, ",")
}
