package lein

import (
	"math"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/examples"
)

// tick lets a redraw happen.
func tick(d time.Duration) {
	time.Sleep(d)
	synctest.Wait()
}

func TestBar(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, s := onScreen(t, 80, 24)
		bar := p.Bar("Copying pages", 10)
		equal(t, s.text(), "Copying pages  "+strings.Repeat("□", 20)+"  0 of 10")
		bar.Add(7)
		tick(redrawEvery)
		equal(t, s.text(), examples.Get(t, "bar"))
		bar.Done()
		bar.Done()
		bar.Add(1)
		p.Println("after")
		equal(t, s.text(), examples.Get(t, "bar")+"\nafter")
	})
}

func TestBarCells(t *testing.T) {
	p, _ := onScreen(t, 80, 24)
	for _, tt := range []struct{ done, total, lit int }{
		{0, 10, 0}, {1, 1000, 0}, {999, 1000, 19}, {1000, 1000, 20}, {12, 10, 20}, {0, 0, 20},
		{math.MaxInt - 1, math.MaxInt, 19}, {math.MaxInt / 2, math.MaxInt, 10},
	} {
		b := &Progress{p: p, done: tt.done, total: tt.total}
		if lit := strings.Count(b.frame(time.Now(), 0)[0], "■"); lit != tt.lit {
			t.Errorf("%d of %d lights %d cells, want %d", tt.done, tt.total, lit, tt.lit)
		}
	}
}

func TestBarRedrawsAtMostTenTimesASecond(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, s := onScreen(t, 80, 24)
		bar := p.Bar("Copying", 1000)
		for range 1000 {
			bar.Add(1)
			time.Sleep(time.Millisecond)
		}
		bar.Done()
		// The first, ten more, and the last.
		if s.writes > 13 {
			t.Errorf("%d writes in a second", s.writes)
		}
	})
}

func TestBarInAFile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, _, err := plain()
		bar := p.Bar("Copying pages", 10)
		bar.Add(1)
		time.Sleep(plainLineEvery)
		bar.Add(1)
		bar.Add(5)
		bar.Done()
		equal(t, err.String(), "Copying pages: 0 of 10\nCopying pages: 2 of 10\n"+examples.Get(t, "bar-plain")+"\n")
	})
}

func TestBarOnANarrowTerminal(t *testing.T) {
	p, s := onScreen(t, 40, 24)
	bar := p.Bar("Copying every page there is", 10)
	bar.Done()
	equal(t, s.text(), "Copying…  "+strings.Repeat("□", 20)+"  0 of 10")
}

func TestLoading(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, s := onScreen(t, 80, 24)
		loading := p.Loading("Loading the model")
		for _, cells := range []string{"□□□", "■□□", "■■□", "■■■", "□□□"} {
			equal(t, s.text(), cells+"  Loading the model")
			if cells == "■■□" {
				equal(t, s.text(), examples.Get(t, "loading"))
			}
			tick(frameEvery)
		}
		loading.Done()
		loading.Done()
		equal(t, s.text(), "")
	})
}

func TestLoadingInAFile(t *testing.T) {
	p, _, err := plain()
	p.Loading("Loading the model").Done()
	equal(t, err.String(), examples.Get(t, "loading-plain")+"\n")
}

func TestSteps(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, s := onScreen(t, 80, 24)
		steps := p.Steps("Create the folders", "Write the files", "Install the linters", "Make the first commit")
		steps.Done()
		steps.Done("14 files")
		equal(t, s.text(), examples.Get(t, "steps"))
		tick(frameEvery)
		equal(t, s.text(), strings.Replace(examples.Get(t, "steps"), "◧", "◨", 1))
		steps.Stop()
		equal(t, s.text(), strings.Replace(examples.Get(t, "steps"), "◧", "□", 1))
		steps.Stop()
		steps.Done()
	})
}

func failing(p *Printer) {
	steps := p.Steps("Create the folders", "Install the linters", "Write the files", "Make the first commit")
	defer steps.Stop()
	steps.Done()
	steps.Skip("not needed")
	steps.Fail("permission denied")
}

func TestStepsFailed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, s := onScreen(t, 80, 24)
		failing(p)
		equal(t, s.text(), examples.Get(t, "steps-failed"))
	})
	p, _, err := plain()
	failing(p)
	equal(t, err.String(), examples.Get(t, "steps-plain")+"\n")
}

func TestStepsTallerThanTheTerminal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, s := onScreen(t, 80, 6)
		names := strings.Split("abcdefghij", "")
		steps := p.Steps(names...)
		equal(t, s.text(), "◧ a\n□ b\n□ c\n□ d\n□ e")
		for range 5 {
			steps.Done()
		}
		equal(t, s.text(), "■ d\n■ e\n◧ f\n□ g\n□ h")
		for range 5 {
			steps.Done()
		}
		equal(t, s.text(), "■ "+strings.Join(names, "\n■ "))
	})
}

func TestPrintingAboveWhatIsRedrawn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, s := onScreen(t, 80, 24)
		steps := p.Steps("a", "b")
		loading := p.Loading("c")
		equal(t, s.text(), "◧ a\n□ b\n□□□  c")
		p.Notice("hello")
		p.Println("result")
		equal(t, s.text(), "hello\nresult\n◧ a\n□ b\n□□□  c")
		loading.Done()
		equal(t, s.text(), "hello\nresult\n◧ a\n□ b")
		steps.Done()
		steps.Done()
		equal(t, s.text(), "hello\nresult\n■ a\n■ b")
	})
}

func TestManyGoroutines(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, s := onScreen(t, 80, 24)
		bar := p.Bar("Copying", 100)
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				for range 10 {
					bar.Add(1)
					p.Println("copied")
					time.Sleep(time.Millisecond)
				}
			})
		}
		wg.Wait()
		bar.Done()
		equal(t, s.text(), strings.Repeat("copied\n", 100)+"Copying  "+strings.Repeat("■", 20)+"  100 of 100")
	})
}
