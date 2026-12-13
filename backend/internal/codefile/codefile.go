package codefile

import "regexp"

var javaPublicClass = regexp.MustCompile(`(?m)^\s*public\s+(?:(?:final|abstract|sealed|strictfp)\s+)*(?:class|interface|enum|record)\s+([A-Za-z_$][A-Za-z0-9_$]*)`)

var names = map[string]string{
	"python":     "main.py",
	"javascript": "main.js",
	"typescript": "main.ts",
	"go":         "main.go",
	"java":       "Main.java",
	"c":          "main.c",
	"c++":        "main.cpp",
	"csharp":     "Main.cs",
	"ruby":       "main.rb",
	"rust":       "main.rs",
	"kotlin":     "Main.kt",
	"php":        "main.php",
}

func Name(pistonLanguage, source string) string {
	if pistonLanguage == "java" {
		if m := javaPublicClass.FindStringSubmatch(source); m != nil {
			return m[1] + ".java"
		}
	}
	if n, ok := names[pistonLanguage]; ok {
		return n
	}
	return "main"
}
