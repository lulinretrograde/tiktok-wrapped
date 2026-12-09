package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// ---------- palette ----------

var (
	cyan  = lipgloss.Color("#25F4EE")
	pink  = lipgloss.Color("#FE2C55")
	white = lipgloss.Color("#FFFFFF")
	grey  = lipgloss.Color("#8A8B91")
	dim   = lipgloss.Color("#3A3B40")

	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(white)
	kicker     = lipgloss.NewStyle().Foreground(grey).Italic(true)
	bigPink    = lipgloss.NewStyle().Bold(true).Foreground(pink)
	bigCyan    = lipgloss.NewStyle().Bold(true).Foreground(cyan)
	label      = lipgloss.NewStyle().Foreground(grey)
	val        = lipgloss.NewStyle().Bold(true).Foreground(white)
	card       = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(pink).
			Padding(1, 4)
)

// ---------- helpers ----------

func fmtNum(n int) string {
	s := fmt.Sprint(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteRune(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// grow eases an int towards its target as the slide animation progresses.
func grow(n int, a float64) int { return int(math.Round(float64(n) * a)) }

func ease(t float64) float64 { return 1 - math.Pow(1-t, 3) }

func logo() string {
	return lipgloss.NewStyle().Foreground(cyan).Render("●") +
		lipgloss.NewStyle().Foreground(pink).Render("●") +
		titleStyle.Render(" wrapped")
}

func hbars(items []kv, width int, a float64) string {
	if len(items) == 0 {
		return label.Render("nothing here")
	}
	maxN, keyW := 0, 0
	for _, it := range items {
		maxN = max(maxN, it.Count)
		keyW = max(keyW, lipgloss.Width(it.Key))
	}
	keyW = min(keyW, 22)
	barW := max(width-keyW-10, 6)
	var lines []string
	for i, it := range items {
		k := it.Key
		if lipgloss.Width(k) > keyW {
			k = string([]rune(k)[:keyW-1]) + "…"
		}
		n := int(math.Round(float64(it.Count) / float64(maxN) * float64(barW) * a))
		c := pink
		if i%2 == 1 {
			c = cyan
		}
		bar := lipgloss.NewStyle().Foreground(c).Render(strings.Repeat("█", max(n, 1)))
		lines = append(lines, fmt.Sprintf("%s %s %s",
			lipgloss.NewStyle().Width(keyW).Foreground(white).Render(k),
			bar,
			label.Render(fmtNum(it.Count))))
	}
	return block(strings.Join(lines, "\n"))
}

var blocks = []rune(" ▁▂▃▄▅▆▇█")

// vbars draws a vertical bar chart of `height` rows with one label per column.
func vbars(vals []int, labels []string, colW, height int, a float64, hi int) string {
	maxV := 1
	for _, v := range vals {
		maxV = max(maxV, v)
	}
	rows := make([]string, height)
	for r := 0; r < height; r++ {
		var b strings.Builder
		for i, v := range vals {
			level := float64(v) / float64(maxV) * float64(height) * a
			fill := level - float64(height-1-r)
			ch := ' '
			switch {
			case fill >= 1:
				ch = '█'
			case fill > 0:
				ch = blocks[int(fill*8)]
			}
			c := cyan
			if i == hi {
				c = pink
			}
			cell := strings.Repeat(string(ch), colW-1) + " "
			b.WriteString(lipgloss.NewStyle().Foreground(c).Render(cell))
		}
		rows[r] = b.String()
	}
	var lb strings.Builder
	for _, l := range labels {
		lb.WriteString(label.Render(lipgloss.PlaceHorizontal(colW, lipgloss.Left, l)))
	}
	return block(strings.Join(rows, "\n") + "\n" + lb.String())
}

// block pads every line to the same width so centring keeps the block's shape.
func block(s string) string {
	return lipgloss.NewStyle().Width(lipgloss.Width(s)).Render(s)
}

func argmax(v []int) int {
	best := 0
	for i := range v {
		if v[i] > v[best] {
			best = i
		}
	}
	return best
}

func stat(name string, n string) string {
	return label.Render(name+"  ") + val.Render(n)
}

func historyRange(s *Stats) string {
	if s.Watched == 0 {
		return label.Render("no watch history in the export for this period")
	}
	return label.Render(fmt.Sprintf("history covers %s → %s", s.WatchFirst.Format("Jan 2"), s.WatchLast.Format("Jan 2")))
}

func yearLabel(s *Stats) string {
	if s.Year == 0 {
		return "all time"
	}
	return fmt.Sprint(s.Year)
}

// ---------- slides ----------

type slide func(s *Stats, a float64, w int) string

var weekdays = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
var months = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

var slides = []slide{
	// 1. intro
	func(s *Stats, a float64, w int) string {
		name := s.DisplayName
		if name == "" {
			name = s.UserName
		}
		big := lipgloss.NewStyle().Bold(true).Foreground(white).
			Background(pink).Padding(0, 2).Render(fmt.Sprintf(" %s ", yearLabel(s)))
		return lipgloss.JoinVertical(lipgloss.Center,
			logo(), "",
			kicker.Render("hey "+name+","),
			titleStyle.Render("here's your TikTok year"), "",
			big, "",
			label.Render("@"+s.UserName), "", "",
			kicker.Render("press → to start"),
		)
	},
	// 2. videos watched
	func(s *Stats, a float64, w int) string {
		hours := s.WatchMinutes / 60
		perDay := 0
		if s.ActiveDays > 0 {
			perDay = s.Watched / s.ActiveDays
		}
		return lipgloss.JoinVertical(lipgloss.Center,
			kicker.Render("you watched"),
			bigPink.Render(fmtNum(grow(s.Watched, a))),
			titleStyle.Render("videos"), "",
			kicker.Render("that's roughly"),
			bigCyan.Render(fmt.Sprintf("%s hours", fmtNum(grow(int(hours), a)))),
			label.Render(fmt.Sprintf("(≈ %.1f days of non-stop scrolling)", hours/24*a)), "",
			stat("active days", fmtNum(s.ActiveDays))+"   "+stat("per day", fmtNum(perDay))+"   "+stat("streak", fmt.Sprintf("%d days", s.LongestStreak)),
			"",
			historyRange(s),
		)
	},
	// 3. sessions
	func(s *Stats, a float64, w int) string {
		ls := s.LongestSession
		return lipgloss.JoinVertical(lipgloss.Center,
			kicker.Render("your biggest day was"),
			bigPink.Render(s.BiggestDay.Format("Monday, January 2")),
			titleStyle.Render(fmt.Sprintf("%s videos in a single day", fmtNum(grow(s.BiggestDayN, a)))), "", "",
			kicker.Render("your longest binge"),
			bigCyan.Render(fmt.Sprintf("%dh %02dm", int(ls.Hours()*a), int(ls.Minutes()*a)%60)),
			label.Render("starting "+s.LongestSessAt.Format("Jan 2 at 15:04")), "",
			stat("scroll sessions", fmtNum(s.Sessions)),
		)
	},
	// 4. hour of day
	func(s *Stats, a float64, w int) string {
		hi := argmax(s.ByHour[:])
		lbls := make([]string, 24)
		for i := range lbls {
			if i%3 == 0 {
				lbls[i] = fmt.Sprint(i)
			}
		}
		persona := "a daytime scroller"
		switch {
		case s.NightShare > 0.15:
			persona = "a certified night owl"
		case hi >= 18:
			persona = "an evening unwinder"
		case hi < 11:
			persona = "an early bird"
		}
		return lipgloss.JoinVertical(lipgloss.Center,
			kicker.Render("you scroll the most at"),
			bigPink.Render(fmt.Sprintf("%02d:00", hi)),
			titleStyle.Render("you're "+persona), "",
			vbars(s.ByHour[:], lbls, 3, 8, a, hi), "",
			label.Render(fmt.Sprintf("%.0f%% of your videos were watched between midnight and 5am", s.NightShare*100)),
		)
	},
	// 5. weekdays + months
	func(s *Stats, a float64, w int) string {
		wd := argmax(s.ByWeekday[:])
		var mv []int
		var ml []string
		hiM := -1
		for i, v := range s.ByMonth {
			if v > 0 {
				if hiM == -1 || v > s.ByMonth[hiM] {
					hiM = i
				}
			}
		}
		for i, v := range s.ByMonth {
			if v > 0 || s.Year == 0 {
				mv = append(mv, v)
				ml = append(ml, months[i])
			}
		}
		hiIdx := 0
		for i, l := range ml {
			if hiM >= 0 && l == months[hiM] {
				hiIdx = i
			}
		}
		top := "-"
		if hiM >= 0 {
			top = months[hiM]
		}
		return lipgloss.JoinVertical(lipgloss.Center,
			kicker.Render("your favourite day to scroll"),
			bigPink.Render(weekdays[wd]+"day"),
			"",
			vbars(s.ByWeekday[:], weekdays, 5, 5, a, wd), "", "",
			kicker.Render("your peak month: ")+bigCyan.Render(top), "",
			vbars(mv, ml, 5, 5, a, hiIdx),
		)
	},
	// 6. likes & shares
	func(s *Stats, a float64, w int) string {
		rate := 0.0
		if s.Watched > 0 {
			rate = float64(s.Likes) / float64(s.Watched) * 100
		}
		return lipgloss.JoinVertical(lipgloss.Center,
			kicker.Render("you dropped"),
			bigPink.Render("♥ "+fmtNum(grow(s.Likes, a))),
			titleStyle.Render("likes"),
			label.Render(fmt.Sprintf("you liked %.1f%% of what you watched", rate)), "",
			stat("★ favourited", fmtNum(grow(s.Favorites, a)))+"   "+
				stat("↻ reposted", fmtNum(grow(s.Reposts, a)))+"   "+
				stat("➤ shared", fmtNum(grow(s.Shares, a))),
			stat("♫ sounds saved", fmtNum(grow(s.FavSounds, a))), "",
			kicker.Render("how you share"),
			hbars(s.ShareMethods, min(w, 56), a),
		)
	},
	// 7. comments
	func(s *Stats, a float64, w int) string {
		var emo []string
		for _, e := range s.CommentEmojis {
			emo = append(emo, e.Key+" "+label.Render(fmt.Sprint(e.Count)))
		}
		quote := s.LongestComment
		if quote == "" {
			quote = "…"
		}
		return lipgloss.JoinVertical(lipgloss.Center,
			kicker.Render("you left"),
			bigPink.Render(fmtNum(grow(s.Comments, a))),
			titleStyle.Render("comments"), "",
			kicker.Render("your go-to words"),
			hbars(s.CommentWords, min(w, 50), a), "",
			kicker.Render("emoji of choice"),
			strings.Join(emo, "   "), "",
			kicker.Render("your longest take"),
			lipgloss.NewStyle().Foreground(white).Italic(true).Width(min(w, 60)).Align(lipgloss.Center).
				Render("“"+quote+"”"),
		)
	},
	// 8. searches
	func(s *Stats, a float64, w int) string {
		return lipgloss.JoinVertical(lipgloss.Center,
			kicker.Render("you searched"),
			bigCyan.Render(fmtNum(grow(s.Searches, a))+" times"), "",
			kicker.Render("your top searches"),
			hbars(s.TopSearches, min(w, 56), a), "",
			stat("first search", "“"+s.FirstSearch+"”"),
			stat("latest search", "“"+s.LastSearch+"”"),
		)
	},
	// 9. DMs
	func(s *Stats, a float64, w int) string {
		bestie := "-"
		if len(s.TopChats) > 0 {
			bestie = "@" + s.TopChats[0].Key
		}
		return lipgloss.JoinVertical(lipgloss.Center,
			kicker.Render("your DM bestie"),
			bigPink.Render(bestie), "",
			stat("sent", fmtNum(grow(s.MsgsSent, a)))+"   "+stat("received", fmtNum(grow(s.MsgsRecv, a))), "",
			kicker.Render("most messages"),
			hbars(s.TopChats, min(w, 56), a), "",
			kicker.Render("what you type the most"),
			hbars(s.TopDMWords, min(w, 46), a),
		)
	},
	// 10. social
	func(s *Stats, a float64, w int) string {
		return lipgloss.JoinVertical(lipgloss.Center,
			kicker.Render("your circle"), "",
			lipgloss.JoinHorizontal(lipgloss.Top,
				lipgloss.JoinVertical(lipgloss.Center, bigPink.Render(fmtNum(grow(s.Followers, a))), label.Render("followers")),
				"        ",
				lipgloss.JoinVertical(lipgloss.Center, bigCyan.Render(fmtNum(grow(s.Following, a))), label.Render("following")),
				"        ",
				lipgloss.JoinVertical(lipgloss.Center, val.Render(s.LikesReceived), label.Render("likes received")),
			), "",
			stat("new followers this year", "+"+fmtNum(s.NewFollowers)),
			stat("people you followed", "+"+fmtNum(s.NewFollowing)),
			stat("profile views logged", fmtNum(s.ProfileViews)),
			stat("posts", fmtNum(s.Posts))+"   "+stat("blocked", fmtNum(s.Blocked)),
		)
	},
	// 11. lives, gifts, shop
	func(s *Stats, a float64, w int) string {
		lines := []string{
			kicker.Render("beyond the feed"), "",
			stat("📺 LIVEs watched", fmtNum(grow(s.LivesWatched, a))) + "   " + stat("comments in LIVEs", fmtNum(s.LiveComments)),
			stat("🎁 gifts sent", fmtNum(s.GiftsSent)),
			stat("📢 ads you tapped", fmtNum(grow(s.AdsClicked, a))),
		}
		if len(s.TopAds) > 0 {
			lines = append(lines, label.Render("   top: "+s.TopAds[0].Key))
		}
		spend := s.OrderSpend
		if spend == "" {
			spend = "0"
		}
		lines = append(lines,
			stat("🛍  shop orders", fmtNum(s.Orders))+"   "+stat("spent", spend),
			stat("🔎 products browsed", fmtNum(s.ProductsBrowsed)),
			stat("📱 logins", fmtNum(s.Logins))+"   "+stat("on", s.TopDevice),
		)
		return lipgloss.JoinVertical(lipgloss.Center, lines...)
	},
	// 12. summary
	func(s *Stats, a float64, w int) string {
		var archetype string
		switch {
		case s.NightShare > 0.15:
			archetype = "The 3AM Philosopher"
		case s.Comments > s.Watched/40:
			archetype = "The Comment Section Regular"
		case s.Shares+s.MsgsSent > s.Watched/20:
			archetype = "The Group Chat Curator"
		case s.Likes > s.Watched/10:
			archetype = "The Generous Liker"
		default:
			archetype = "The Silent Scroller"
		}
		bestie, topSearch := "-", "-"
		if len(s.TopChats) > 0 {
			bestie = "@" + s.TopChats[0].Key
		}
		if len(s.TopSearches) > 0 {
			topSearch = s.TopSearches[0].Key
		}
		row := func(k, v string) string {
			return lipgloss.NewStyle().Width(18).Foreground(grey).Render(k) + val.Render(v)
		}
		return lipgloss.JoinVertical(lipgloss.Center,
			logo(), kicker.Render(yearLabel(s)+" in review"), "",
			kicker.Render("you are"),
			lipgloss.NewStyle().Bold(true).Foreground(white).Background(pink).Padding(0, 2).Render(archetype), "",
			block(lipgloss.JoinVertical(lipgloss.Left,
				row("videos watched", fmtNum(s.Watched)),
				row("hours scrolled", fmt.Sprintf("~%s", fmtNum(int(s.WatchMinutes/60)))),
				row("likes", fmtNum(s.Likes)),
				row("comments", fmtNum(s.Comments)),
				row("peak hour", fmt.Sprintf("%02d:00", argmax(s.ByHour[:]))),
				row("DM bestie", bestie),
				row("top search", topSearch),
			)), "",
			label.Render(fmt.Sprintf("lifetime: %s videos watched to the end", fmtNum(s.LifetimeToEnd))), "",
			kicker.Render("thanks for scrolling  ·  q to quit"),
		)
	},
}

// ---------- bubbletea model ----------

type tickMsg time.Time

type model struct {
	stats   *Stats
	idx     int
	anim    float64
	started time.Time
	w, h    int
}

const animDur = 700 * time.Millisecond

func tick() tea.Cmd {
	return tea.Tick(16*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Init() tea.Cmd { return tick() }

func (m model) goTo(i int) (model, tea.Cmd) {
	if i < 0 || i >= len(slides) || i == m.idx {
		return m, nil
	}
	m.idx, m.anim, m.started = i, 0, time.Now()
	return m, tick()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tickMsg:
		p := float64(time.Since(m.started)) / float64(animDur)
		if p >= 1 {
			m.anim = 1
			return m, nil
		}
		m.anim = ease(p)
		return m, tick()
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case "right", "l", " ", "enter", "n":
			return m.goTo(m.idx + 1)
		case "left", "h", "p", "backspace":
			return m.goTo(m.idx - 1)
		case "home", "g":
			return m.goTo(0)
		case "end", "G":
			return m.goTo(len(slides) - 1)
		}
	case tea.MouseMsg:
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			if msg.X < m.w/3 {
				return m.goTo(m.idx - 1)
			}
			return m.goTo(m.idx + 1)
		}
	}
	return m, nil
}

func (m model) progress(width int) string {
	n := len(slides)
	seg := max((width-(n-1))/n, 1)
	var parts []string
	for i := 0; i < n; i++ {
		c := dim
		if i <= m.idx {
			c = white
		}
		parts = append(parts, lipgloss.NewStyle().Foreground(c).Render(strings.Repeat("━", seg)))
	}
	return strings.Join(parts, " ")
}

func (m model) View() string {
	if m.w == 0 {
		return ""
	}
	inner := min(m.w-12, 72)
	body := slides[m.idx](m.stats, m.anim, inner)
	c := card
	if m.idx%2 == 1 {
		c = c.BorderForeground(cyan)
	}
	box := c.Width(inner + 8).Align(lipgloss.Center).Render(body)
	help := label.Render(fmt.Sprintf("%d/%d   ←/→ navigate · q quit", m.idx+1, len(slides)))
	ui := lipgloss.JoinVertical(lipgloss.Center, m.progress(lipgloss.Width(box)), "", box, "", help)
	if m.h == 0 {
		return ui
	}
	return lipgloss.Place(m.w, m.h, lipgloss.Center, lipgloss.Center, ui)
}

// version is set at build time via -ldflags "-X main.version=…".
var version = "dev"

func main() {
	year := flag.Int("year", -1, "year to wrap (default: latest year in the data, 0 = all time)")
	tz := flag.String("tz", "", "IANA timezone for hours and days, e.g. Europe/Berlin (default: local)")
	printAll := flag.Bool("print", false, "print slides to stdout instead of opening the interactive view")
	only := flag.Int("slide", 0, "with -print, print only this slide (1-based)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: %s [flags] [user_data_tiktok.json | export.zip]\n\nflags:\n", filepath.Base(os.Args[0]))
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("tiktok-wrapped", version)
		return
	}
	path := flag.Arg(0)
	if path == "" {
		path = "user_data_tiktok.json"
		for _, p := range []string{"user_data_tiktok.json", "user_data_tiktok.zip"} {
			if _, err := os.Stat(p); err == nil {
				path = p
				break
			}
		}
	}
	if *tz != "" {
		l, err := time.LoadLocation(*tz)
		if err != nil {
			fmt.Fprintln(os.Stderr, "bad timezone:", err)
			os.Exit(1)
		}
		loc = l
	}
	e, err := loadExport(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not read export:", err)
		flag.Usage()
		os.Exit(1)
	}
	y := *year
	if y < 0 {
		y = latestYear(e)
	}
	m := model{stats: compute(e, y), started: time.Now()}
	if *printAll {
		if *only < 0 || *only > len(slides) {
			fmt.Fprintf(os.Stderr, "-slide must be between 1 and %d\n", len(slides))
			os.Exit(1)
		}
		// Honour CLICOLOR_FORCE with full colour so piped output (e.g. into
		// a screenshot tool) keeps the real palette.
		if os.Getenv("CLICOLOR_FORCE") != "" && os.Getenv("COLORTERM") == "truecolor" {
			lipgloss.SetColorProfile(termenv.TrueColor)
		}
		m.w, m.h, m.anim = 90, 0, 1
		for i := range slides {
			if *only != 0 && i != *only-1 {
				continue
			}
			m.idx = i
			fmt.Println(m.View())
		}
		return
	}
	if _, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
