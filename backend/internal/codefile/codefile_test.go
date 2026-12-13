package codefile

import "testing"

func TestName(t *testing.T) {
	cases := []struct{ lang, src, want string }{
		{"java", "public class Solution {\n  public static void main(String[] a) {}\n}", "Solution.java"},
		{"java", "import java.util.*;\n\npublic final class App {}", "App.java"},
		{"java", "class Hidden {}\n", "Main.java"},
		{"java", "", "Main.java"},
		{"python", "print(1)", "main.py"},
		{"c++", "int main(){}", "main.cpp"},
		{"brainfuck", "+", "main"},
	}
	for _, c := range cases {
		if got := Name(c.lang, c.src); got != c.want {
			t.Errorf("Name(%q, %q) = %q, want %q", c.lang, c.src, got, c.want)
		}
	}
}
