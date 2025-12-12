package main

import (
    "os"
)

func main() {
    if len(os.Args) != 2 {
        os.Stdout.WriteString("\n")
        return
    }

    s := os.Args[1]

    // Extract words manually (alphanumeric only)
    words := splitWords(s)

    if len(words) == 0 {
        os.Stdout.WriteString("\n")
        return
    }

    if len(words) == 1 {
        os.Stdout.WriteString(words[0] + "\n")
        return
    }

    // Rotate left: first becomes last
    first := words[0]
    rotated := words[1:]
    rotated = append(rotated, first)

    // Print with single spaces
    for i := 0; i < len(rotated); i++ {
        os.Stdout.WriteString(rotated[i])
        if i < len(rotated)-1 {
            os.Stdout.WriteString(" ")
        }
    }
    os.Stdout.WriteString("\n")
}

// splitWords extracts alphanumeric words only
func splitWords(s string) []string {
    words := []string{}
    word := ""

    for i := 0; i < len(s); i++ {
        c := s[i]

        // Check alphanumeric manually
        if isAlphaNum(c) {
            word += string(c)
        } else {
            if word != "" {
                words = append(words, word)
                word = ""
            }
        }
    }

    if word != "" {
        words = append(words, word)
    }

    return words
}

func isAlphaNum(c byte) bool {
    return (c >= 'a' && c <= 'z') ||
        (c >= 'A' && c <= 'Z') ||
        (c >= '0' && c <= '9')
}
