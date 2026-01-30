package main

import (
    "fmt"
    "os"
    ascii "fs/Ascii"
)

func main() {
    // validate arguments
    args := os.Args
    if len(args) != 3 {
        fmt.Printf("Usage: go run . [STRING] [BANNER]i\n\n")
        fmt.Printf("Banners: standard | shadow | thinkertoy\n")
        return
    }
    // validate option
    banner := args[2]
    switch banner {
    case "standard", "shadow", "thinkertoy":
        banner += ".txt"
    default:
        fmt.Printf("Usage: go run . [STRING] [BANNER]\n\n")
        fmt.Printf("Banners: standard | shadow | thinkertoy\n")
        return
    }
    // validate input string
    userInput := args[1]
    for _, c := range userInput {
        if c < 32 || c > 126 {
            fmt.Printf("Error: Unsuppored type of character: %s\n", string(c))
            return
        }
    }
    // validate banner file
    bannerInput, readBannerError := os.ReadFile("banners/" + banner)
    if readBannerError != nil {
        fmt.Printf("Internal Error!\n")
        return
    }
    bannerOutput := ascii.PrintArt(userInput, string(bannerInput))
    fmt.Print(bannerOutput)
}