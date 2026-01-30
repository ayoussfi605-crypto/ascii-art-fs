package ascii

import "strings"

// Prints the input text on the represented banner style
func PrintArt(input, banner string) string {
	bannermap := Bannertomap(banner)
	parts := strings.Split(input, "\\n")
	if onlyneln(parts) {
		parts = parts[1:]
	}
	res := ""
	for _, part := range parts {
		if part == "" {
			res += "\n"
			continue
		}
		res += Atoa(part, bannermap)
	}
	return res
}

// store the banner in a map charachter by characher and set the key to the char in the intpute and the value to the art of the char in the baner
func Bannertomap(banner string) map[rune][]string {
	bannerln := strings.Split(banner, "\n")
	bannermap := make(map[rune][]string)
	charindex := 32
	for i := 1; i < len(bannerln); i += 9 {
		if i+8 > len(bannerln) {
			break
		}
		charart := bannerln[i : i+8]
		bannermap[rune(charindex)] = charart
		charindex++
	}
	return bannermap
}
// add the art to the resaulte line by line

// add the art to the resaulte line by line
func Atoa(input string, banermap map[rune][]string) string {
	res := ""
	for i := 0; i < 8; i++ {
		for _, ch := range input {
			art := banermap[ch]
			res += art[i]
		}
		res += "\n"
	}
	return res
}


// checks if the string represented in the slice has only newlines
func onlyneln(parts []string) bool {
	for _, p := range parts {
		if p != "" {
			return false
		}
	}
	return true
}
