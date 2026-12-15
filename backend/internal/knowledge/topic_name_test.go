package knowledge

import "testing"

func TestCheckTopicName(t *testing.T) {
	for _, bad := range []string{"frontend/react-hooks-rules", "dsa/two_pointers", "a/b/c"} {
		if checkTopicName(bad) == nil {
			t.Errorf("%q: want rejected", bad)
		}
	}
	for _, ok := range []string{"React hooks rules", "TCP/IP", "CI/CD", "react-hooks", "Input/Output basics"} {
		if err := checkTopicName(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
}
