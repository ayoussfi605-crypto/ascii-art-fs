# Ascii-art FS
### Description:
`ascii-art-fs` is a Go program that converts a string into graphical text using ASCII art.  
You can choose between multiple banner styles to control how the output is rendered.

The program also validates input and rejects unsupported characters.

### Supported Characters:
Only standard printable ASCII characters are allowed:
```go
ASCII range: 32 → 126
```
If the input contains characters outside this range, the program returns an error instead of producing broken output.

### Available Banners:
- <span style="font-weight: bold;color: rgb(0, 174, 255)">standard</span>
- <span style="font-weight: bold;color: rgb(0, 174, 255)">shadow</span>
- <span style="font-weight: bold;color: rgb(0, 174, 255)">thinkertoy</span>

### Usage:
```sh
go run main.go "Your text here" [banner]
```
Example:
```sh
go run main.go "Hello" standard
```

### Example Output:
<pre style="font-weight: bold;color: rgb(255, 251, 0)">
 _    _          _   _          
| |  | |        | | | |         
| |__| |   ___  | | | |   ___   
|  __  |  / _ \ | | | |  / _ \  
| |  | | |  __/ | | | | | (_) | 
|_|  |_|  \___| |_| |_|  \___/  
                                
                                
</pre>

### Project Structure:
<pre  style="color: #00a2ff">
<b>fs</b>
├── ascii
│   └── ascii.go
├── banners
│   ├── shadow.txt
│   ├── standard.txt
│   └── thinkertoy.txt
├── go.mod
├── main.go
└── README.md
</pre>

### Technologies:
- <span style="font-weight: bold; color: #fff; background: rgb(0, 102, 255); padding: 6px; border-radius: 6px">Golang</span>
