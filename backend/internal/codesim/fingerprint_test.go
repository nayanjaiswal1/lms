package codesim

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const twoSum = `def two_sum(nums, target):
    seen = {}
    for i, n in enumerate(nums):
        if target - n in seen:
            return [seen[target - n], i]
        seen[n] = i
    return []
`

func TestTokensKeepsCodeThatLooksLikeComments(t *testing.T) {
	require.Equal(t, []string{"#", "include", "<", "stdio", ".", "h", ">"}, Tokens("c", "#include <stdio.h> // io\n/* block */"))
	require.Equal(t, []string{"url", "=", `"http://x#y"`}, Tokens("python", `url = "http://x#y"  # the site`))
	require.Equal(t, []string{"s", "=", `'''a # b'''`}, Tokens("python", "s = '''a # b'''"))
	require.Equal(t, []string{"x", "=", `"a\"b"`, ";"}, Tokens("javascript", `x = "a\"b"; // c`))
}

func TestFingerprintIgnoresCommentsAndLayoutButNotRenames(t *testing.T) {
	reformatted := "# copied\ndef two_sum(nums,target):\n  seen={}\n  for i,n in enumerate(nums):\n    if target-n in seen: return [seen[target-n],i]\n    seen[n]=i\n  return []"
	require.InDelta(t, 1.0, Jaccard(Fingerprint("python", twoSum), Fingerprint("python", reformatted)), 1e-9)

	renamed := "def f(a, t):\n    m = {}\n    for k, v in enumerate(a):\n        if t - v in m:\n            return [m[t - v], k]\n        m[v] = k\n    return []\n"
	require.Less(t, Jaccard(Fingerprint("python", twoSum), Fingerprint("python", renamed)), 0.9)
}

func TestFingerprintSkipsTrivialCode(t *testing.T) {
	require.Nil(t, Fingerprint("python", "print(input())"))
}

func TestJaccard(t *testing.T) {
	require.InDelta(t, 0.5, Jaccard([]int64{1, 2, 3}, []int64{2, 3, 4}), 1e-9)
	require.Zero(t, Jaccard(nil, []int64{1}))
}
