//go:build slow

// Loại đầu vào: Kiếp tối thật chơi qua API (băng đảng, quan tham, lừa đảo) và Kiếp sáng đối chứng (khoa cử/quan lại, buôn bán, binh nghiệp) với seed cố định, nhật ký Hành vi + Sùng đạo + tuổi chết của các Kiếp đó, Phán xét của từng Vũ trụ quan có Tôn giáo xét (Âm phủ – Lục đạo, Kitô giáo theo từng hệ phái, Hồi giáo, Bắc Âu nếu có), thẻ bắt giữ (bị bắt hay chưa bao giờ bị bắt)

package engine_test

// Black-box probe of the after-death balance rules of docs/game-design.md (Life, balance rules, "after phase
// 4b"): 30–70% of dark Lives are never caught, and no Cosmology punishes dark Lives systematically (at least
// one treats them equal or better). Lives are played through the public engine API with a forced Pursuit,
// the way the proof paths are simulated; each finished Life is then judged by every Faith of every Cosmology
// (engine.Judge on the Life's own Deeds, Devotion and age), and "punished" means a hell-like Realm (any hell,
// Jahannam, Hel, the hungry ghosts), not Purgatory or Limbo.

import (
	"math/rand/v2"
	"runtime"
	"strings"
	"sync"
	"testing"

	"cestlavie/server/balance"
	"cestlavie/server/content"
	"cestlavie/server/internal/engine"
)

type adLife struct {
	onPath    int
	caught    bool
	territory string
	devotion  int
	age       int
	deeds     []engine.Deed
}

func adPlay(c *content.Bundle, pursuit string, seed uint64) (adLife, error) {
	var out adLife
	pick := rand.New(rand.NewPCG(seed, 0x51ed2701))
	year := c.World.From + int(rand.New(rand.NewPCG(seed, 0x7c15)).IntN(c.World.To-c.World.From+1))
	l, err := engine.Start(c, seed, engine.Birth{Year: year})
	if err != nil {
		return out, err
	}
	def := c.DefaultPursuit().ID
	for l.Status() != engine.Dead {
		if l.Status() == engine.Deciding {
			d := l.Pending()
			if strings.HasPrefix(d.EventID, balance.ArrestPrefix) {
				out.caught = true
			}
			if _, err := l.Choose(d.Choices[pick.IntN(len(d.Choices))].ID); err != nil {
				return out, err
			}
			continue
		}
		main := def
		for _, p := range l.Pursuits() {
			if p.ID == pursuit && p.Available {
				main = pursuit
				out.onPath++
			}
		}
		at := l.Year()
		if err := l.SetPursuit(at, main, ""); err != nil && l.Year() == at && l.Status() == engine.Running {
			return out, err
		}
	}
	out.territory = l.Origin().Territory
	out.devotion = l.Stats().Devotion
	out.age = l.Age()
	out.deeds = l.Deeds()
	return out, nil
}

// adPlayMany plays n Lives of a Pursuit and keeps those that walked it for at least five years.
func adPlayMany(t *testing.T, c *content.Bundle, pursuit string, n int, seed uint64) []adLife {
	t.Helper()
	res := make([]adLife, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	w := runtime.NumCPU()
	for k := range w {
		wg.Go(func() {
			for i := k; i < n; i += w {
				res[i], errs[i] = adPlay(c, pursuit, seed+uint64(i))
			}
		})
	}
	wg.Wait()
	var out []adLife
	for i, r := range res {
		if errs[i] != nil {
			t.Fatalf("%s Life %d: %v", pursuit, i, errs[i])
		}
		if r.onPath >= 5 {
			out = append(out, r)
		}
	}
	if len(out) < n/4 {
		t.Fatalf("only %d of %d %s Lives walked the path for five years", len(out), n, pursuit)
	}
	return out
}

func TestAfterDeathBalanceProbe(t *testing.T) {
	c := uwLoad(t)
	const n = 1500
	var dark, bright []adLife
	for i, p := range []string{"gang", "corrupt", "con"} {
		dark = append(dark, adPlayMany(t, c, p, n, 900000+uint64(i)*100000)...)
	}
	for i, p := range []string{"civil", "trade", "military"} {
		bright = append(bright, adPlayMany(t, c, p, n, 1900000+uint64(i)*100000)...)
	}

	t.Run("never_caught_share_of_dark_lives", func(t *testing.T) {
		never := 0
		for _, l := range dark {
			if !l.caught {
				never++
			}
		}
		share := float64(never) / float64(len(dark))
		t.Logf("%d of %d dark Lives (%.0f%%) were never caught", never, len(dark), 100*share)
		if share < 0.30 || share > 0.70 {
			t.Errorf("%.0f%% of dark Lives were never caught, want 30–70%%", 100*share)
		}
	})

	t.Run("no_cosmology_punishes_dark_lives_systematically", func(t *testing.T) {
		punished := func(ls []adLife, j abJudge) float64 {
			k := 0
			for _, l := range ls {
				terr := j.territory
				if terr == "" {
					terr = l.territory
				}
				if abPunished(c, engine.Judge(c, terr, j.faith, false, l.devotion, l.age, l.deeds).Realm) {
					k++
				}
			}
			return float64(k) / float64(len(ls))
		}
		fair, judged := 0, 0
		for _, co := range c.Afterlife.Cosmologies {
			judges := abJudgesInto(c, co.ID)
			if len(judges) == 0 {
				continue
			}
			judged++
			var d, b float64
			for _, j := range judges {
				d += punished(dark, j)
				b += punished(bright, j)
			}
			d, b = d/float64(len(judges)), b/float64(len(judges))
			t.Logf("Cosmology %s (%d Faiths): %.0f%% of dark Lives punished, %.0f%% of bright Lives", co.ID, len(judges), 100*d, 100*b)
			if d >= 0.9 {
				t.Errorf("Cosmology %s punishes %.0f%% of dark Lives: systematic punishment (ADR 0002)", co.ID, 100*d)
			}
			if d <= b+0.02 {
				fair++
			}
		}
		if judged < 3 {
			t.Errorf("only %d Cosmologies judge any Faith; the Underworld, Christianity and Islam all should", judged)
		}
		if fair == 0 {
			t.Error("every Cosmology punishes dark Lives more often than bright ones; at least one must treat them equal or better")
		}
	})
}
