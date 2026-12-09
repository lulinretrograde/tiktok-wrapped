package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ---------- raw export shapes (only the fields we use) ----------

type dated struct {
	Date string `json:"Date"`
}

type export struct {
	Comment struct {
		Comments struct {
			CommentsList []struct {
				Date    string `json:"date"`
				Comment string `json:"comment"`
			} `json:"CommentsList"`
		} `json:"Comments"`
	} `json:"Comment"`

	DirectMessage struct {
		DirectMessages struct {
			ChatHistory map[string][]struct {
				Date    string `json:"Date"`
				From    string `json:"From"`
				Content string `json:"Content"`
			} `json:"ChatHistory"`
		} `json:"Direct Messages"`
	} `json:"Direct Message"`

	Likes struct {
		FavoriteVideos struct {
			List []dated `json:"FavoriteVideoList"`
		} `json:"Favorite Videos"`
		FavoriteSounds struct {
			List []dated `json:"FavoriteSoundList"`
		} `json:"Favorite Sounds"`
		LikeList struct {
			List []struct {
				Date string `json:"date"`
			} `json:"ItemFavoriteList"`
		} `json:"Like List"`
	} `json:"Likes and Favorites"`

	Post struct {
		Posts struct {
			VideoList []struct {
				Date  string `json:"Date"`
				Likes string `json:"Likes"`
			} `json:"VideoList"`
		} `json:"Posts"`
	} `json:"Post"`

	Profile struct {
		Follower struct {
			FansList []dated `json:"FansList"`
		} `json:"Follower"`
		Following struct {
			Following []dated `json:"Following"`
		} `json:"Following"`
		ProfileInfo struct {
			ProfileMap struct {
				DisplayName    string `json:"displayName"`
				UserName       string `json:"userName"`
				FollowerCount  int    `json:"followerCount"`
				FollowingCount int    `json:"followingCount"`
				LikesReceived  string `json:"likesReceived"`
			} `json:"ProfileMap"`
		} `json:"Profile Info"`
		ProfileViews struct {
			List []dated `json:"ProfileViewList"`
		} `json:"ProfileViews"`
		BlockList struct {
			List []dated `json:"BlockList"`
		} `json:"Block List"`
	} `json:"Profile And Settings"`

	Live struct {
		WatchLive struct {
			Map map[string]struct {
				WatchTime string `json:"WatchTime"`
				Comments  []any  `json:"Comments"`
			} `json:"WatchLiveMap"`
		} `json:"Watch Live History"`
	} `json:"TikTok Live"`

	Shop struct {
		Orders struct {
			Map map[string]struct {
				OrderDate  string `json:"order_date"`
				TotalPrice string `json:"total_price"`
			} `json:"OrderHistories"`
		} `json:"Order History"`
		Browsing struct {
			List []struct {
				Date string `json:"browsing_date"`
			} `json:"ProductBrowsingHistories"`
		} `json:"Product Browsing History"`
	} `json:"TikTok Shop"`

	Activity struct {
		Summary struct {
			Map struct {
				Commented int `json:"videosCommentedOnSinceAccountRegistration"`
				Shared    int `json:"videosSharedSinceAccountRegistration"`
				Watched   int `json:"videosWatchedToTheEndSinceAccountRegistration"`
			} `json:"ActivitySummaryMap"`
		} `json:"Activity Summary"`
		Ads struct {
			List []struct {
				Date  string `json:"CreateTime"`
				Title string `json:"AdTitle"`
			} `json:"AdsVisitHistoryList"`
		} `json:"Ads Visit History"`
		Login struct {
			List []struct {
				Date        string `json:"Date"`
				DeviceModel string `json:"DeviceModel"`
			} `json:"LoginHistoryList"`
		} `json:"Login History"`
		Purchases struct {
			SendGifts struct {
				List []struct {
					Date       string `json:"Date"`
					GiftAmount string `json:"GiftAmount"`
					UserName   string `json:"UserName"`
				} `json:"SendGifts"`
			} `json:"SendGifts"`
		} `json:"Purchases"`
		Reposts struct {
			List []dated `json:"RepostList"`
		} `json:"Reposts"`
		Searches struct {
			List []struct {
				Date string `json:"Date"`
				Term string `json:"SearchTerm"`
			} `json:"SearchList"`
		} `json:"Searches"`
		Shares struct {
			List []struct {
				Date   string `json:"Date"`
				Method string `json:"Method"`
			} `json:"ShareHistoryList"`
		} `json:"Share History"`
		Watch struct {
			List []dated `json:"VideoList"`
		} `json:"Watch History"`
	} `json:"Your Activity"`
}

// ---------- computed stats ----------

type kv struct {
	Key   string
	Count int
}

type Stats struct {
	Year        int // 0 = all time
	DisplayName string
	UserName    string

	// watching
	Watched        int
	WatchFirst     time.Time
	WatchLast      time.Time
	ActiveDays     int
	WatchMinutes   float64
	Sessions       int
	LongestSession time.Duration
	LongestSessAt  time.Time
	BiggestDay     time.Time
	BiggestDayN    int
	ByHour         [24]int
	ByWeekday      [7]int
	ByMonth        [12]int
	NightShare     float64 // 0–5 am
	LongestStreak  int
	LifetimeToEnd  int

	// engagement
	Likes, Favorites, FavSounds, Reposts, Shares int
	ShareMethods                                 []kv

	// comments
	Comments        int
	CommentWords    []kv
	CommentEmojis   []kv
	LongestComment  string
	LifetimeComment int

	// searches
	Searches    int
	TopSearches []kv
	FirstSearch string
	LastSearch  string

	// DMs
	MsgsSent, MsgsRecv int
	TopChats           []kv
	TopDMWords         []kv

	// social
	Followers, Following       int
	NewFollowers, NewFollowing int
	ProfileViews, Blocked      int
	Posts, PostLikes           int
	LikesReceived              string

	// lives, shop, ads
	LivesWatched, LiveComments int
	GiftsSent                  int
	GiftTargets                []kv
	AdsClicked                 int
	TopAds                     []kv
	Orders                     int
	OrderSpend                 string
	ProductsBrowsed            int
	TopDevice                  string
	Logins                     int
}

var loc = time.Local

func parseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "UTC"))
	t, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.UTC)
	if err != nil {
		return time.Time{}, false
	}
	return t.In(loc), true
}

func inYear(s string, year int) (time.Time, bool) {
	t, ok := parseTime(s)
	if !ok {
		return t, false
	}
	return t, year == 0 || t.Year() == year
}

func topN(m map[string]int, n int) []kv {
	out := make([]kv, 0, len(m))
	for k, v := range m {
		out = append(out, kv{k, v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Key < out[j].Key
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// Words too common to be interesting (English + German, since exports are often localised).
var stopwords = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`the a an and or but is are was were be to of in on at for it this that i you he she we they me my your
		so just not no yes do did does have has had what who how why when with as if its it's im i'm u ur lol like dont don't
		der die das und oder aber ist sind war ich du er sie es wir ihr mich dich mir dir ein eine einen einem einer nicht
		ja nein zu im in mit auf für von den dem des so was wie wer hat habe hab bin bist auch noch schon nur mal man da
		dann wenn weil doch aus an am um oh ok okay als bei sein seine mein meine dein deine kann halt hier dass nach vor
		über unter oder alle alles mehr sehr gut gibt wird werden wurde will muss soll kein keine einfach immer jetzt
		heute warum weil weiß eben also uns euch ihm ihn ihr sich sind can will would get got all out about one there
		then them their just really know think yeah hast haben habt bist gibts`) {
		stopwords[w] = true
	}
}

func isEmoji(r rune) bool {
	return (r >= 0x1F300 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF)
}

func tokenize(s string, words, emojis map[string]int) {
	for _, r := range s {
		if isEmoji(r) {
			emojis[string(r)]++
		}
	}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(unicode.IsLetter(r) || r == '\'')
	}) {
		w = strings.Trim(w, "'")
		if len([]rune(w)) < 3 || stopwords[w] {
			continue
		}
		words[w]++
	}
}

// loadExport reads a TikTok export, either the plain JSON file or the .zip
// TikTok offers for download (detected by content, not by extension).
func loadExport(p string) (*export, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	magic := make([]byte, 4)
	n, _ := io.ReadFull(f, magic)
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	if n == 4 && bytes.Equal(magic, []byte("PK\x03\x04")) {
		st, err := f.Stat()
		if err != nil {
			return nil, err
		}
		return decodeZip(f, st.Size())
	}
	return decode(f)
}

func decode(r io.Reader) (*export, error) {
	var e export
	if err := json.NewDecoder(r).Decode(&e); err != nil {
		return nil, fmt.Errorf("not a TikTok JSON export: %w", err)
	}
	return &e, nil
}

// decodeZip finds the export JSON inside a zip archive. It prefers a file
// named user_data_tiktok.json and otherwise takes the largest .json file.
func decodeZip(r io.ReaderAt, size int64) (*export, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, fmt.Errorf("reading zip: %w", err)
	}
	var pick *zip.File
	for _, zf := range zr.File {
		name := path.Base(zf.Name)
		if zf.FileInfo().IsDir() || strings.HasPrefix(name, ".") || !strings.EqualFold(path.Ext(name), ".json") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(name), "user_data_tiktok") {
			pick = zf
			break
		}
		if pick == nil || zf.UncompressedSize64 > pick.UncompressedSize64 {
			pick = zf
		}
	}
	if pick == nil {
		return nil, errors.New("zip contains no .json file; request the export in JSON format")
	}
	rc, err := pick.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return decode(rc)
}

// latestYear picks the most recent year that has watch history.
func latestYear(e *export) int {
	y := 0
	for _, v := range e.Activity.Watch.List {
		if t, ok := parseTime(v.Date); ok && t.Year() > y {
			y = t.Year()
		}
	}
	if y == 0 {
		y = time.Now().Year()
	}
	return y
}

func compute(e *export, year int) *Stats {
	s := &Stats{Year: year}
	pm := e.Profile.ProfileInfo.ProfileMap
	s.DisplayName, s.UserName = pm.DisplayName, pm.UserName
	s.Followers, s.Following, s.LikesReceived = pm.FollowerCount, pm.FollowingCount, pm.LikesReceived
	s.LifetimeToEnd = e.Activity.Summary.Map.Watched
	s.LifetimeComment = e.Activity.Summary.Map.Commented

	// ----- watch history -----
	var times []time.Time
	for _, v := range e.Activity.Watch.List {
		if t, ok := inYear(v.Date, year); ok {
			times = append(times, t)
		}
	}
	sort.Slice(times, func(i, j int) bool { return times[i].Before(times[j]) })
	s.Watched = len(times)
	days := map[string]int{}
	night := 0
	for _, t := range times {
		s.ByHour[t.Hour()]++
		s.ByWeekday[(int(t.Weekday())+6)%7]++ // Monday first
		s.ByMonth[int(t.Month())-1]++
		days[t.Format("2006-01-02")]++
		if t.Hour() < 5 {
			night++
		}
	}
	if len(times) > 0 {
		s.WatchFirst, s.WatchLast = times[0], times[len(times)-1]
		s.NightShare = float64(night) / float64(len(times))
	}
	s.ActiveDays = len(days)
	for d, n := range days {
		if n > s.BiggestDayN {
			s.BiggestDayN = n
			s.BiggestDay, _ = time.ParseInLocation("2006-01-02", d, loc)
		}
	}
	// streak of consecutive active days
	dayList := make([]string, 0, len(days))
	for d := range days {
		dayList = append(dayList, d)
	}
	sort.Strings(dayList)
	streak := 0
	var prev time.Time
	for _, d := range dayList {
		t, _ := time.ParseInLocation("2006-01-02", d, loc)
		if !prev.IsZero() && t.Sub(prev) <= 25*time.Hour {
			streak++
		} else {
			streak = 1
		}
		if streak > s.LongestStreak {
			s.LongestStreak = streak
		}
		prev = t
	}
	// Watch time estimate: gaps between consecutive videos count as watching
	// (capped), a gap > 30 min starts a new session.
	const sessionGap = 30 * time.Minute
	const maxPerVideo = 3 * time.Minute
	const tailVideo = 20 * time.Second
	var total time.Duration
	var sessStart time.Time
	for i, t := range times {
		if i == 0 || t.Sub(times[i-1]) > sessionGap {
			if i > 0 {
				total += tailVideo
				if d := times[i-1].Sub(sessStart); d > s.LongestSession {
					s.LongestSession, s.LongestSessAt = d, sessStart
				}
			}
			s.Sessions++
			sessStart = t
			continue
		}
		gap := t.Sub(times[i-1])
		if gap > maxPerVideo {
			gap = maxPerVideo
		}
		total += gap
	}
	if len(times) > 0 {
		total += tailVideo
		if d := times[len(times)-1].Sub(sessStart); d > s.LongestSession {
			s.LongestSession, s.LongestSessAt = d, sessStart
		}
	}
	s.WatchMinutes = total.Minutes()

	// ----- likes / favorites / shares -----
	for _, v := range e.Likes.LikeList.List {
		if _, ok := inYear(v.Date, year); ok {
			s.Likes++
		}
	}
	for _, v := range e.Likes.FavoriteVideos.List {
		if _, ok := inYear(v.Date, year); ok {
			s.Favorites++
		}
	}
	for _, v := range e.Likes.FavoriteSounds.List {
		if _, ok := inYear(v.Date, year); ok {
			s.FavSounds++
		}
	}
	for _, v := range e.Activity.Reposts.List {
		if _, ok := inYear(v.Date, year); ok {
			s.Reposts++
		}
	}
	methods := map[string]int{}
	for _, v := range e.Activity.Shares.List {
		if _, ok := inYear(v.Date, year); ok {
			s.Shares++
			m := v.Method
			if m == "" {
				m = "other"
			}
			methods[m]++
		}
	}
	s.ShareMethods = topN(methods, 5)

	// ----- comments -----
	words, emojis := map[string]int{}, map[string]int{}
	for _, c := range e.Comment.Comments.CommentsList {
		if _, ok := inYear(c.Date, year); !ok {
			continue
		}
		s.Comments++
		tokenize(c.Comment, words, emojis)
		if len([]rune(c.Comment)) > len([]rune(s.LongestComment)) && len([]rune(c.Comment)) < 220 {
			s.LongestComment = c.Comment
		}
	}
	s.CommentWords = topN(words, 8)
	s.CommentEmojis = topN(emojis, 8)

	// ----- searches -----
	searches := map[string]int{}
	var firstT, lastT time.Time
	for _, v := range e.Activity.Searches.List {
		t, ok := inYear(v.Date, year)
		if !ok {
			continue
		}
		term := strings.ToLower(strings.TrimSpace(v.Term))
		if term == "" {
			continue
		}
		s.Searches++
		searches[term]++
		if firstT.IsZero() || t.Before(firstT) {
			firstT, s.FirstSearch = t, v.Term
		}
		if t.After(lastT) {
			lastT, s.LastSearch = t, v.Term
		}
	}
	s.TopSearches = topN(searches, 8)

	// ----- DMs -----
	chats := map[string]int{}
	dmWords := map[string]int{}
	for k, msgs := range e.DirectMessage.DirectMessages.ChatHistory {
		name := strings.TrimSuffix(strings.TrimPrefix(k, "Chat History with "), ":")
		for _, m := range msgs {
			if _, ok := inYear(m.Date, year); !ok {
				continue
			}
			chats[name]++
			if m.From == s.UserName {
				s.MsgsSent++
				if !strings.Contains(m.Content, "://") {
					tokenize(m.Content, dmWords, map[string]int{})
				}
			} else {
				s.MsgsRecv++
			}
		}
	}
	s.TopChats = topN(chats, 6)
	s.TopDMWords = topN(dmWords, 6)

	// ----- social -----
	for _, v := range e.Profile.Follower.FansList {
		if _, ok := inYear(v.Date, year); ok {
			s.NewFollowers++
		}
	}
	for _, v := range e.Profile.Following.Following {
		if _, ok := inYear(v.Date, year); ok {
			s.NewFollowing++
		}
	}
	for _, v := range e.Profile.ProfileViews.List {
		if _, ok := inYear(v.Date, year); ok {
			s.ProfileViews++
		}
	}
	for _, v := range e.Profile.BlockList.List {
		if _, ok := inYear(v.Date, year); ok {
			s.Blocked++
		}
	}
	for _, v := range e.Post.Posts.VideoList {
		if _, ok := inYear(v.Date, year); ok {
			s.Posts++
			n, _ := strconv.Atoi(v.Likes)
			s.PostLikes += n
		}
	}

	// ----- lives, gifts, ads, shop, logins -----
	for _, v := range e.Live.WatchLive.Map {
		if _, ok := inYear(v.WatchTime, year); ok {
			s.LivesWatched++
			s.LiveComments += len(v.Comments)
		}
	}
	gifts := map[string]int{}
	for _, v := range e.Activity.Purchases.SendGifts.List {
		if _, ok := inYear(v.Date, year); ok {
			n, err := strconv.Atoi(v.GiftAmount)
			if err != nil {
				n = 1
			}
			s.GiftsSent += n
			gifts[v.UserName] += n
		}
	}
	s.GiftTargets = topN(gifts, 3)
	ads := map[string]int{}
	for _, v := range e.Activity.Ads.List {
		if _, ok := inYear(v.Date, year); ok {
			s.AdsClicked++
			if v.Title != "" && v.Title != "N/A" {
				ads[v.Title]++
			}
		}
	}
	s.TopAds = topN(ads, 3)
	spend := map[string]float64{}
	for _, o := range e.Shop.Orders.Map {
		if _, ok := inYear(o.OrderDate, year); ok {
			s.Orders++
			if f := strings.Fields(o.TotalPrice); len(f) == 2 {
				v, _ := strconv.ParseFloat(f[0], 64)
				spend[f[1]] += v
			}
		}
	}
	var parts []string
	for cur, v := range spend {
		parts = append(parts, strconv.FormatFloat(v, 'f', 2, 64)+" "+cur)
	}
	sort.Strings(parts)
	s.OrderSpend = strings.Join(parts, " + ")
	for _, v := range e.Shop.Browsing.List {
		if _, ok := inYear(v.Date, year); ok {
			s.ProductsBrowsed++
		}
	}
	devices := map[string]int{}
	for _, v := range e.Activity.Login.List {
		if _, ok := inYear(v.Date, year); ok {
			s.Logins++
			devices[v.DeviceModel]++
		}
	}
	if d := topN(devices, 1); len(d) > 0 {
		s.TopDevice = d[0].Key
	}
	return s
}
