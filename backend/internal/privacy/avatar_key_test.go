package privacy

import "testing"

func TestAvatarBlobKey(t *testing.T) {
	for url, want := range map[string]string{
		"http://minio:9000/mindforge/avatars/u1/ab.jpg":    "avatars/u1/ab.jpg",
		"https://cdn.example/b/avatars/u1/ab.jpg?v=2":      "avatars/u1/ab.jpg",
		"https://lh3.googleusercontent.com/a/photo":        "",
		"http://minio:9000/mindforge/avatars/other/ab.jpg": "",
		"": "",
	} {
		if got := avatarBlobKey(url, "u1"); got != want {
			t.Errorf("avatarBlobKey(%q) = %q, want %q", url, got, want)
		}
	}
}
