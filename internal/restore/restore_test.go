package restore

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func TestPinnedModelAndContext(t *testing.T) {
	if got := fmt.Sprintf("%x", sha256.Sum256(compressed)); got != "c00688e86f93c9db54db55e209c51f5318543f0692d4e46b73ec9a0e5898eecc" {
		t.Fatal(got)
	}
	m, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for in, want := range map[string]string{
		"Hom nay troi dep qua":                                  "Hôm nay trời đẹp quá",
		"Toi mua doi dep moi.":                                  "Tôi mua đôi dép mới.",
		"Hom qua toi di qua truong hoc.":                        "Hôm qua tôi đi qua trường học.",
		"Ha Noi la thu do cua Viet Nam":                         "Hà Nội là thủ đô của Việt Nam",
		"Toi yeu tieng Viet.":                                   "Tôi yêu tiếng Việt.",
		"Hôm  nay\ttroi đẹp qua!\n":                             "Hôm  nay\ttrời đẹp quá!\n",
		"https://viet.vn/ban co+to@example.vn ma_01 A123 12.50": "https://viet.vn/ban co+to@example.vn ma_01 A123 12.50",
	} {
		if got := m.Restore(in).Text; got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
	if got := m.Next("trường", "hoc"); got != "học" {
		t.Fatal(got)
	}
	if got := m.Restore("xyzzy"); got.Text != "xyzzy" || len(got.Review) != 1 {
		t.Fatal(got)
	}
}
