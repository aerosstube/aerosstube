package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	fontMono = "ui-monospace,SFMono-Regular,'SF Mono',Menlo,Consolas,monospace"
	fontSans = "-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif"

	bgOuter     = "#161925"
	bgInner     = "#1d2233"
	bgSlot      = "#121520"
	borderColor = "#343d58"
	borderHi    = "#4a567a"
	cream       = "#f4efe6"
	muted       = "#9aa5be"
	dim         = "#75809c"
	amber       = "#f6ae2d"
	cyan        = "#38bdf8"
	terra       = "#e86a58"
	mint        = "#52b788"
	woodTop     = "#6b442a"
	woodMid     = "#4e301d"
	woodDark    = "#2d1a0f"
)

const graphQLQuery = `
query($login: String!) {
  user(login: $login) {
    repositories(first: 30, ownerAffiliations: OWNER, isFork: false, privacy: PUBLIC) {
      nodes {
        ...repoFields
      }
    }
    contributionsCollection {
      totalCommitContributions
      totalPullRequestContributions
      contributionCalendar {
        totalContributions
        weeks {
          contributionDays { contributionCount weekday }
        }
      }
    }
  }
  mirixCleaner: repository(owner: "Mirix-Software", name: "mirix-cleaner") {
    ...repoFields
  }
}

fragment repoFields on Repository {
  name
  description
  stargazerCount
  pushedAt
  primaryLanguage { name }
  languages(first: 10, orderBy: {field: SIZE, direction: DESC}) {
    edges { size node { name } }
  }
  releases(first: 10, orderBy: {field: CREATED_AT, direction: DESC}) {
    totalCount
    nodes { tagName isDraft isPrerelease publishedAt }
  }
}
`

type graphQLRequest struct {
	Query     string            `json:"query"`
	Variables map[string]string `json:"variables"`
}

type graphQLResponse struct {
	Data struct {
		User         *userData `json:"user"`
		MirixCleaner *repoNode `json:"mirixCleaner"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

type userData struct {
	Repositories struct {
		Nodes []repoNode `json:"nodes"`
	} `json:"repositories"`
	ContributionsCollection struct {
		TotalCommitContributions      int `json:"totalCommitContributions"`
		TotalPullRequestContributions int `json:"totalPullRequestContributions"`
		ContributionCalendar          struct {
			TotalContributions int `json:"totalContributions"`
			Weeks              []struct {
				ContributionDays []struct {
					ContributionCount int `json:"contributionCount"`
					Weekday           int `json:"weekday"`
				} `json:"contributionDays"`
			} `json:"weeks"`
		} `json:"contributionCalendar"`
	} `json:"contributionsCollection"`
}

type repoNode struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	StargazerCount int    `json:"stargazerCount"`
	PushedAt       string `json:"pushedAt"`
	Languages      struct {
		Edges []struct {
			Size int `json:"size"`
			Node struct {
				Name string `json:"name"`
			} `json:"node"`
		} `json:"edges"`
	} `json:"languages"`
	Releases struct {
		TotalCount int           `json:"totalCount"`
		Nodes      []releaseNode `json:"nodes"`
	} `json:"releases"`
}

type releaseNode struct {
	TagName      string `json:"tagName"`
	IsDraft      bool   `json:"isDraft"`
	IsPrerelease bool   `json:"isPrerelease"`
	PublishedAt  string `json:"publishedAt"`
}

type weekdayCount struct {
	label string
	count int
}

type langShare struct {
	name string
	pct  float64
}

type cartHalfConfig struct {
	name    string
	version string
	lang    string
	accent  string
	langBG  string
	desc1   string
	desc2   string
	stars   int
	dateStr string
	sprite  func(ox, oy, s int) string
	slotNum string
}

func fetchGitHubData(username, token string) (*userData, *repoNode, error) {
	if token == "" {
		return nil, nil, errors.New("GITHUB_TOKEN is required for GraphQL API")
	}

	payload, err := json.Marshal(graphQLRequest{
		Query:     graphQLQuery,
		Variables: map[string]string{"login": username},
	})
	if err != nil {
		return nil, nil, err
	}

	req, err := http.NewRequest(http.MethodPost, "https://api.github.com/graphql", bytes.NewReader(payload))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", username+"-profile-updater")

	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, fmt.Errorf("github graphql status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var parsed graphQLResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, nil, err
	}
	if len(parsed.Errors) > 0 {
		msgs := make([]string, len(parsed.Errors))
		for i, e := range parsed.Errors {
			msgs[i] = e.Message
		}
		return nil, nil, fmt.Errorf("graphql errors: %s", strings.Join(msgs, "; "))
	}
	if parsed.Data.User == nil {
		return nil, nil, fmt.Errorf("user %q not found", username)
	}
	return parsed.Data.User, parsed.Data.MirixCleaner, nil
}

func steppedFrame(w, h int, fill, stroke string, rivets bool) string {
	n := 4
	pts := fmt.Sprintf(
		"%d,1 %d,1 %d,%d %d,%d %d,%d %d,%d %d,%d %d,%d %d,%d 1,%d 1,%d %d,%d",
		n, w-n, w-n, n, w-1, n, w-1, h-n, w-n, h-n, w-n, h-1, n, h-1, n, h-n, h-n, n, n, n,
	)

	var riv strings.Builder
	if rivets {
		coords := [][2]int{{8, 8}, {w - 11, 8}, {8, h - 11}, {w - 11, h - 11}}
		for _, pt := range coords {
			fmt.Fprintf(&riv, `<rect x="%d" y="%d" width="3" height="3" fill="%s" opacity="0.75"/>`, pt[0], pt[1], amber)
		}
	}
	return fmt.Sprintf(`<polygon points="%s" fill="%s" stroke="%s" stroke-width="1.5"/>%s`, pts, fill, stroke, riv.String())
}

func pixelStar(x, y, s int, col string) string {
	pattern := []string{
		"...X...",
		"...X...",
		".XXXXX.",
		"..XXX..",
		"..X.X..",
		".X...X.",
	}
	var out strings.Builder
	for r, row := range pattern {
		for c := 0; c < len(row); c++ {
			if row[c] == 'X' {
				fmt.Fprintf(&out, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, x+c*s, y+r*s, s, s, col)
			}
		}
	}
	return out.String()
}

func renderSprite(ox, oy, s int, grid []string, cmap map[byte]string) string {
	var out strings.Builder
	fmt.Fprintf(&out, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s" stroke="%s" stroke-width="1.5"/>`, ox-6, oy-6, 12*s+12, 12*s+12, bgSlot, borderColor)
	for r, row := range grid {
		for c := 0; c < len(row); c++ {
			if col, ok := cmap[row[c]]; ok {
				fmt.Fprintf(&out, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, ox+c*s, oy+r*s, s, s, col)
			}
		}
	}
	return out.String()
}

func spritePhencord(ox, oy, s int) string {
	grid := []string{
		"....OOOO....",
		"..OOAAAOO...",
		".OAACCCCAAO.",
		".OACWWWWCAO.",
		".OACW..WCAO.",
		".OACW..WCAO.",
		".OACWWWWCAO.",
		"..OACCCCAAO.",
		"..OOAAAAOO..",
		"...OOAAOO...",
		"....OOOO....",
		".....OO.....",
	}
	cmap := map[byte]string{'O': "#993629", 'A': terra, 'C': amber, 'W': cream}
	return renderSprite(ox, oy, s, grid, cmap)
}

func spriteMirix(ox, oy, s int) string {
	grid := []string{
		"CCCCCCCCCCCC",
		"CR.Y.M.....C",
		"CCCCCCCCCCCC",
		"C..........C",
		"C.....AA...C",
		"C....AA....C",
		"C...AA.....C",
		"C..YYYY....C",
		"C.YYYYYY...C",
		"C.Y.YY.Y...C",
		"C..........C",
		"CCCCCCCCCCCC",
	}
	cmap := map[byte]string{'C': cyan, 'R': terra, 'Y': amber, 'M': mint, 'A': "#b57445"}
	return renderSprite(ox, oy, s, grid, cmap)
}

func spriteKodik(ox, oy, s int) string {
	grid := []string{
		"..M......M..",
		"...M....M...",
		".MMMMMMMMMM.",
		"M..........M",
		"M...WW.....M",
		"M...WWWW...M",
		"M...WWWWW..M",
		"M...WWWW...M",
		"M...WW.....M",
		"M..........M",
		".MMMMMMMMMM.",
		"..M......M..",
	}
	cmap := map[byte]string{'M': mint, 'W': cream}
	return renderSprite(ox, oy, s, grid, cmap)
}

func sliceDate(ts string) string {
	if len(ts) >= 10 {
		return ts[:10]
	}
	return ts
}

func latestStableRelease(repo repoNode) (string, string) {
	var published []releaseNode
	for _, r := range repo.Releases.Nodes {
		if !r.IsDraft {
			published = append(published, r)
		}
	}

	var chosen *releaseNode
	for i := range published {
		r := &published[i]
		if !r.IsPrerelease && !strings.Contains(strings.ToLower(r.TagName), "nightly") {
			chosen = r
			break
		}
	}
	if chosen == nil && len(published) > 0 {
		chosen = &published[0]
	}
	if chosen == nil {
		return "", sliceDate(repo.PushedAt)
	}

	tag := chosen.TagName
	if len(tag) > 14 {
		tag = strings.SplitN(tag, "-", 2)[0]
	}
	dt := chosen.PublishedAt
	if dt == "" {
		dt = repo.PushedAt
	}
	return tag, sliceDate(dt)
}

func buildCartPhencord(version string, stars int, dateStr string) string {
	const w, h = 760, 146

	vw := 0
	vBadge := ""
	if version != "" {
		vw = max(54, int(float64(len(version))*7.4+16))
		vBadge = fmt.Sprintf(
			`<rect x="192" y="25" width="%d" height="21" fill="%s" stroke="%s" stroke-width="1.2"/>`+
				`<text x="%.0f" y="39" text-anchor="middle" fill="%s" font-family="%s" font-size="11" font-weight="700">%s</text>`,
			vw, bgSlot, amber, 192+float64(vw)/2, amber, fontMono, html.EscapeString(version),
		)
	}

	langX := 192
	if version != "" {
		langX = 192 + vw + 8
	}

	starTxt := strconv.Itoa(stars)
	starX := 712 - max(0, (len(starTxt)-1)*9)

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" fill="none">
  %s
  <rect x="86" y="14" width="654" height="4" fill="%s"/>
  <rect x="10" y="24" width="8" height="3" fill="%s"/>
  <rect x="10" y="34" width="8" height="3" fill="%s"/>
  <rect x="10" y="44" width="8" height="3" fill="%s"/>
  <rect x="10" y="54" width="8" height="3" fill="%s"/>

  %s

  <text x="86" y="42" fill="%s" font-family="%s" font-size="19" font-weight="800">phencord</text>
  %s
  <rect x="%d" y="25" width="46" height="21" fill="#2b191a" stroke="%s" stroke-width="1.2"/>
  <text x="%d" y="39" text-anchor="middle" fill="%s" font-family="%s" font-size="11" font-weight="700">Rust</text>

  %s
  <text x="%d" y="40" fill="%s" font-family="%s" font-size="14" font-weight="800">%s</text>

  <text x="86" y="70" fill="#d8e0ef" font-family="%s" font-size="13.5">Native Rust mod loader for Discord Phoenix with 180 built-in Vencord plugins</text>
  <text x="86" y="90" fill="%s" font-family="%s" font-size="12.5">Custom .theme.css support and cross-platform GUI installer</text>

  <text x="86" y="116" fill="%s" font-family="%s" font-size="11">CARTRIDGE 01 · FLAGSHIP</text>
  <text x="740" y="116" text-anchor="end" fill="%s" font-family="%s" font-size="11">UPDATED %s</text>

  <rect x="0" y="%d" width="%d" height="4" fill="%s"/>
  <rect x="0" y="%d" width="%d" height="4" fill="%s"/>
  <rect x="0" y="%d" width="%d" height="4" fill="%s"/>
  <rect x="28" y="%d" width="18" height="4" fill="#1a0e08"/>
  <rect x="%d" y="%d" width="18" height="4" fill="#1a0e08"/>
</svg>`,
		w, h, w, h,
		steppedFrame(w, h-14, bgInner, borderHi, false),
		terra, borderHi, borderHi, borderHi, borderHi,
		spritePhencord(34, 30, 3),
		cream, fontMono,
		vBadge,
		langX, terra,
		langX+23, terra, fontMono,
		pixelStar(starX-20, 28, 2, amber),
		starX, amber, fontMono, starTxt,
		fontSans,
		muted, fontSans,
		dim, fontMono,
		muted, fontMono, html.EscapeString(dateStr),
		h-12, w, woodTop,
		h-8, w, woodMid,
		h-4, w, woodDark,
		h-4,
		w-46, h-4,
	)
}

func buildCartHalf(cfg cartHalfConfig) string {
	const w, h = 374, 150

	badgeX := 84
	var badges strings.Builder
	if cfg.version != "" {
		vw := int(float64(len(cfg.version))*7.2 + 16)
		fmt.Fprintf(
			&badges,
			`<rect x="%d" y="47" width="%d" height="20" fill="%s" stroke="%s" stroke-width="1.2"/>`+
				`<text x="%.0f" y="60.5" text-anchor="middle" fill="%s" font-family="%s" font-size="10.5" font-weight="700">%s</text>`,
			badgeX, vw, bgSlot, amber, float64(badgeX)+float64(vw)/2, amber, fontMono, html.EscapeString(cfg.version),
		)
		badgeX += vw + 7
	}
	lw := int(float64(len(cfg.lang))*7.2 + 18)
	fmt.Fprintf(
		&badges,
		`<rect x="%d" y="47" width="%d" height="20" fill="%s" stroke="%s" stroke-width="1.2"/>`+
			`<text x="%.0f" y="60.5" text-anchor="middle" fill="%s" font-family="%s" font-size="10.5" font-weight="700">%s</text>`,
		badgeX, lw, cfg.langBG, cfg.accent, float64(badgeX)+float64(lw)/2, cfg.accent, fontMono, html.EscapeString(cfg.lang),
	)

	starSVG := ""
	if cfg.stars > 0 {
		stxt := strconv.Itoa(cfg.stars)
		sx := 340 - max(0, (len(stxt)-1)*9)
		starSVG = pixelStar(sx-20, 22, 2, amber) +
			fmt.Sprintf(`<text x="%d" y="34" fill="%s" font-family="%s" font-size="13.5" font-weight="800">%s</text>`, sx, amber, fontMono, stxt)
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" fill="none">
  %s
  <rect x="16" y="10" width="%d" height="3.5" fill="%s"/>

  %s

  <text x="84" y="37" fill="%s" font-family="%s" font-size="16" font-weight="800">%s</text>
  %s
  %s

  <text x="18" y="92" fill="#d8e0ef" font-family="%s" font-size="12.5">%s</text>
  <text x="18" y="109" fill="%s" font-family="%s" font-size="12">%s</text>

  <text x="18" y="128" fill="%s" font-family="%s" font-size="10">SLOT %s</text>
  <text x="%d" y="128" text-anchor="end" fill="%s" font-family="%s" font-size="10.5">%s</text>

  <rect x="0" y="%d" width="%d" height="4" fill="%s"/>
  <rect x="0" y="%d" width="%d" height="3" fill="%s"/>
  <rect x="0" y="%d" width="%d" height="3" fill="%s"/>
</svg>`,
		w, h, w, h,
		steppedFrame(w, h-12, bgInner, borderHi, false),
		w-32, cfg.accent,
		cfg.sprite(24, 28, 3),
		cream, fontMono, html.EscapeString(cfg.name),
		badges.String(),
		starSVG,
		fontSans, html.EscapeString(cfg.desc1),
		muted, fontSans, html.EscapeString(cfg.desc2),
		dim, fontMono, cfg.slotNum,
		w-18, muted, fontMono, html.EscapeString(cfg.dateStr),
		h-10, w, woodTop,
		h-6, w, woodMid,
		h-3, w, woodDark,
	)
}

func buildStatsSVG(
	contribs, commits, prs, releases, reposCount, starsTotal, last7Days, todayCount int,
	weekdays []weekdayCount,
	topLangs []langShare,
	otherDetail string,
) string {
	const (
		w     = 760
		h     = 404
		baseY = 330
	)

	maxV := 1
	peakDay := ""
	peakVal := -1
	for _, wd := range weekdays {
		if wd.count > maxV {
			maxV = wd.count
		}
		if wd.count > peakVal {
			peakVal = wd.count
			peakDay = wd.label
		}
	}

	var barSVG strings.Builder
	for i, wd := range weekdays {
		bx := 52 + i*60
		isPeak := wd.count == peakVal && wd.count > 0
		col := cyan
		if isPeak {
			col = amber
		}

		nBricks := 0
		if wd.count > 0 {
			nBricks = max(1, int(math.RoundToEven((float64(wd.count)/float64(maxV))*10)))
		}

		var bricks strings.Builder
		for b := 0; b < nBricks; b++ {
			by := baseY - (b+1)*11
			fmt.Fprintf(
				&bricks,
				`<rect x="%d" y="%d" width="34" height="9" fill="%s"/>`+
					`<rect x="%d" y="%d" width="34" height="2" fill="#ffffff" opacity="0.22"/>`+
					`<rect x="%d" y="%d" width="34" height="2" fill="#000000" opacity="0.25"/>`,
				bx, by, col, bx, by, bx, by+7,
			)
		}
		if nBricks == 0 {
			fmt.Fprintf(&bricks, `<rect x="%d" y="%d" width="34" height="3" fill="#3a435e"/>`, bx, baseY-3)
		}
		topY := baseY - nBricks*11

		crown := ""
		valY := topY - 8
		if isPeak {
			cx, cy := bx+5, topY-18
			crown = fmt.Sprintf(
				`<rect x="%d" y="%d" width="24" height="5" fill="%s"/>`+
					`<rect x="%d" y="%d" width="4" height="6" fill="%s"/>`+
					`<rect x="%d" y="%d" width="4" height="8" fill="%s"/>`+
					`<rect x="%d" y="%d" width="4" height="6" fill="%s"/>`+
					`<rect x="%d" y="%d" width="6" height="3" fill="%s"/>`+
					`<rect x="%d" y="%d" width="6" height="3" fill="%s"/>`+
					`<rect x="%d" y="%d" width="2" height="2" fill="%s"/>`,
				cx, cy+8, amber,
				cx, cy+2, amber,
				cx+10, cy, amber,
				cx+20, cy+2, amber,
				cx+4, cy+5, terra,
				cx+14, cy+5, terra,
				cx+11, cy+9, cyan,
			)
			valY = topY - 24
		}

		valCol := dim
		if wd.count > 0 {
			valCol = col
		}
		dayCol := muted
		if isPeak {
			dayCol = amber
		}

		fmt.Fprintf(
			&barSVG,
			`<g>%s%s<text x="%d" y="%d" text-anchor="middle" fill="%s" font-family="%s" font-size="12" font-weight="800">%d</text></g>`+
				`<text x="%d" y="352" text-anchor="middle" fill="%s" font-family="%s" font-size="11" font-weight="700">%s</text>`,
			bricks.String(), crown, bx+17, valY, valCol, fontMono, wd.count,
			bx+17, dayCol, fontMono, wd.label,
		)
	}

	langColors := []string{terra, cyan, mint}
	barX := 520.0
	const totalBarW = 198.0
	var segRects, legendRows strings.Builder
	for idx, lang := range topLangs {
		col := langColors[idx%len(langColors)]
		sw := math.Max(3.0, totalBarW*(lang.pct/100.0))
		if idx == len(topLangs)-1 {
			sw = math.Max(3.0, (520.0+totalBarW)-barX)
		}
		rectW := math.Max(1.0, sw-1.5)
		fmt.Fprintf(&segRects, `<rect x="%.1f" y="188" width="%.1f" height="14" fill="%s"/>`, barX, rectW, col)
		if idx == 0 {
			fmt.Fprintf(&segRects, `<rect x="%.1f" y="188" width="%.1f" height="3" fill="#ffffff" opacity="0.2"/>`, barX, rectW)
		}
		barX += sw

		ly := 224 + idx*28
		fmt.Fprintf(
			&legendRows,
			`<rect x="518" y="%d" width="10" height="10" fill="%s"/>`+
				`<text x="536" y="%d" fill="%s" font-family="%s" font-size="12.5" font-weight="700">%s</text>`+
				`<text x="720" y="%d" text-anchor="end" fill="%s" font-family="%s" font-size="12.5" font-weight="700">%.1f%%</text>`,
			ly, col,
			ly+9, cream, fontMono, html.EscapeString(lang.name),
			ly+9, col, fontMono, lang.pct,
		)
	}

	starWord := "stars"
	if starsTotal == 1 {
		starWord = "star"
	}
	repoWord := "repos"
	if reposCount == 1 {
		repoWord = "repo"
	}

	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" fill="none">
  %s

  <rect x="24" y="21" width="10" height="10" fill="%s"/>
  <rect x="26" y="23" width="6" height="6" fill="%s"/>
  <rect x="28" y="25" width="2" height="2" fill="%s"/>
  <text x="44" y="30" fill="%s" font-family="%s" font-size="13" font-weight="800">TELEMETRY HUD</text>
  <text x="164" y="30" fill="%s" font-family="%s" font-size="12">/ 12-MONTH LIVE LOG</text>
  <text x="736" y="30" text-anchor="end" fill="%s" font-family="%s" font-size="11.5">AUTO-UPDATED VIA ACTIONS</text>
  <line x1="20" y1="44" x2="740" y2="44" stroke="%s"/>

  <g transform="translate(24, 58)">
    <rect x="0" y="0" width="168" height="68" fill="%s" stroke="%s" stroke-width="1.5"/>
    <rect x="2" y="2" width="164" height="3" fill="%s"/>
    <text x="84" y="38" text-anchor="middle" fill="%s" font-family="%s" font-size="26" font-weight="800">%d</text>
    <text x="84" y="56" text-anchor="middle" fill="%s" font-family="%s" font-size="10.5" font-weight="700">CONTRIBUTIONS</text>

    <rect x="181" y="0" width="168" height="68" fill="%s" stroke="%s" stroke-width="1.5"/>
    <text x="265" y="38" text-anchor="middle" fill="%s" font-family="%s" font-size="26" font-weight="800">%d</text>
    <text x="265" y="56" text-anchor="middle" fill="%s" font-family="%s" font-size="10.5" font-weight="700">COMMITS</text>

    <rect x="362" y="0" width="168" height="68" fill="%s" stroke="%s" stroke-width="1.5"/>
    <text x="446" y="38" text-anchor="middle" fill="%s" font-family="%s" font-size="26" font-weight="800">%d</text>
    <text x="446" y="56" text-anchor="middle" fill="%s" font-family="%s" font-size="10.5" font-weight="700">PULL REQUESTS</text>

    <rect x="543" y="0" width="168" height="68" fill="%s" stroke="%s" stroke-width="1.5"/>
    <text x="627" y="38" text-anchor="middle" fill="%s" font-family="%s" font-size="26" font-weight="800">%d</text>
    <text x="627" y="56" text-anchor="middle" fill="%s" font-family="%s" font-size="10.5" font-weight="700">RELEASES</text>
  </g>

  <rect x="24" y="142" width="464" height="228" fill="%s" stroke="%s" stroke-width="1.5"/>
  <text x="40" y="166" fill="%s" font-family="%s" font-size="12.5" font-weight="800">WEEKDAY RHYTHM · 12M</text>
  <text x="472" y="166" text-anchor="end" fill="%s" font-family="%s" font-size="11.5" font-weight="700">PEAK: %s %d</text>

  <line x1="40" y1="220" x2="472" y2="220" stroke="#232a3e" stroke-dasharray="3 4"/>
  <line x1="40" y1="275" x2="472" y2="275" stroke="#232a3e" stroke-dasharray="3 4"/>
  <line x1="40" y1="330" x2="472" y2="330" stroke="%s"/>
  %s

  <rect x="502" y="142" width="234" height="228" fill="%s" stroke="%s" stroke-width="1.5"/>
  <text x="518" y="166" fill="%s" font-family="%s" font-size="12.5" font-weight="800">LANGUAGE MIX</text>
  <text x="720" y="166" text-anchor="end" fill="%s" font-family="%s" font-size="11">100%%</text>

  <rect x="518" y="186" width="202" height="18" fill="%s" stroke="%s" stroke-width="1.2"/>
  %s
  %s

  <text x="518" y="313" fill="%s" font-family="%s" font-size="10">%s</text>
  <line x1="518" y1="328" x2="720" y2="328" stroke="%s"/>
  <text x="518" y="352" fill="%s" font-family="%s" font-size="11.5">%d public %s</text>
  %s
  <text x="666" y="352" fill="%s" font-family="%s" font-size="11.5" font-weight="700">%d %s</text>

  <text x="24" y="391" fill="%s" font-family="%s" font-size="10.5">Click any cartridge above to open its repo on GitHub.</text>
  <text x="736" y="391" text-anchor="end" fill="%s" font-family="%s" font-size="10.5">LAST 7D: %d · TODAY: %d</text>
</svg>`,
		w, h, w, h,
		steppedFrame(w, h, bgOuter, borderColor, true),
		amber, bgOuter, amber,
		cream, fontMono,
		dim, fontMono,
		muted, fontMono,
		borderColor,
		bgInner, borderHi, amber, amber, fontMono, contribs, muted, fontMono,
		bgInner, borderColor, cream, fontMono, commits, muted, fontMono,
		bgInner, borderColor, cream, fontMono, prs, muted, fontMono,
		bgInner, borderColor, cream, fontMono, releases, muted, fontMono,
		bgSlot, borderColor,
		cream, fontMono,
		amber, fontMono, peakDay, peakVal,
		borderColor,
		barSVG.String(),
		bgSlot, borderColor,
		cream, fontMono,
		dim, fontMono,
		bgInner, borderHi,
		segRects.String(),
		legendRows.String(),
		dim, fontMono, html.EscapeString(otherDetail),
		borderColor,
		muted, fontMono, reposCount, repoWord,
		pixelStar(646, 341, 2, amber),
		amber, fontMono, starsTotal, starWord,
		dim, fontMono,
		dim, fontMono, last7Days, todayCount,
	)
}

func validateXML(svg string) error {
	dec := xml.NewDecoder(strings.NewReader(svg))
	for {
		if _, err := dec.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
	}
}

func writeValidated(path, svg string) error {
	if err := validateXML(svg); err != nil {
		return fmt.Errorf("invalid svg for %s: %w", filepath.Base(path), err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(svg), 0o644); err != nil {
		return err
	}
	fmt.Printf("Updated %s (%d bytes)\n", filepath.Base(path), len(svg))
	return nil
}

func round1(v float64) float64 {
	return math.RoundToEven(v*10) / 10
}

func run() error {
	username := os.Getenv("GITHUB_USERNAME")
	if username == "" {
		username = "aerosstube"
	}
	token := os.Getenv("GITHUB_TOKEN")

	user, mirixCleaner, err := fetchGitHubData(username, token)
	if err != nil {
		return err
	}

	var repos []repoNode
	byName := make(map[string]repoNode)
	for _, r := range user.Repositories.Nodes {
		if strings.EqualFold(r.Name, username) {
			continue
		}
		repos = append(repos, r)
		byName[r.Name] = r
	}
	if mirixCleaner != nil {
		if _, exists := byName[mirixCleaner.Name]; !exists {
			repos = append(repos, *mirixCleaner)
			byName[mirixCleaner.Name] = *mirixCleaner
		}
	}

	cc := user.ContributionsCollection
	cal := cc.ContributionCalendar
	totalReleases := 0
	totalStars := 0
	for _, r := range repos {
		totalReleases += r.Releases.TotalCount
		totalStars += r.StargazerCount
	}

	var rawWD [7]int
	var dailyCounts []int
	for _, wk := range cal.Weeks {
		for _, day := range wk.ContributionDays {
			if day.Weekday >= 0 && day.Weekday < 7 {
				rawWD[day.Weekday] += day.ContributionCount
			}
			dailyCounts = append(dailyCounts, day.ContributionCount)
		}
	}
	todayCount := 0
	last7Days := 0
	if len(dailyCounts) > 0 {
		todayCount = dailyCounts[len(dailyCounts)-1]
		start := max(0, len(dailyCounts)-7)
		for _, c := range dailyCounts[start:] {
			last7Days += c
		}
	}
	weekdays := []weekdayCount{
		{label: "MON", count: rawWD[1]},
		{label: "TUE", count: rawWD[2]},
		{label: "WED", count: rawWD[3]},
		{label: "THU", count: rawWD[4]},
		{label: "FRI", count: rawWD[5]},
		{label: "SAT", count: rawWD[6]},
		{label: "SUN", count: rawWD[0]},
	}

	langBytes := make(map[string]int)
	totalBytes := 0
	for _, r := range repos {
		for _, edge := range r.Languages.Edges {
			langBytes[edge.Node.Name] += edge.Size
			totalBytes += edge.Size
		}
	}
	if totalBytes == 0 {
		totalBytes = 1
	}

	ranked := make([]langShare, 0, len(langBytes))
	for name, size := range langBytes {
		ranked = append(ranked, langShare{name: name, pct: float64(size) * 100.0 / float64(totalBytes)})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].pct != ranked[j].pct {
			return ranked[i].pct > ranked[j].pct
		}
		return ranked[i].name < ranked[j].name
	})

	var topLangs []langShare
	var otherDetail string
	if len(ranked) >= 3 {
		l0 := round1(ranked[0].pct)
		l1 := round1(ranked[1].pct)
		otherPct := math.Max(0.1, round1(100.0-l0-l1))
		topLangs = []langShare{
			{name: ranked[0].name, pct: l0},
			{name: ranked[1].name, pct: l1},
			{name: "Other", pct: otherPct},
		}
		thirdPct := round1(ranked[2].pct)
		restPct := math.Max(0.0, round1(otherPct-thirdPct))
		shortThird := ranked[2].name
		if shortThird == "TypeScript" {
			shortThird = "TS"
		}
		otherDetail = fmt.Sprintf("%s %.1f%% / Shell & other %.1f%%", shortThird, thirdPct, restPct)
	} else if len(ranked) > 0 {
		for _, item := range ranked {
			topLangs = append(topLangs, langShare{name: item.name, pct: round1(item.pct)})
		}
		otherDetail = "Public repositories"
	} else {
		topLangs = []langShare{{name: "Rust", pct: 100.0}}
		otherDetail = "Public repositories"
	}

	assetsDir := "assets"
	if r, ok := byName["phencord"]; ok {
		ver, dt := latestStableRelease(r)
		if err := writeValidated(filepath.Join(assetsDir, "cart-phencord.svg"), buildCartPhencord(ver, r.StargazerCount, dt)); err != nil {
			return err
		}
	}

	if r, ok := byName["mirix-cleaner"]; ok {
		ver, dt := latestStableRelease(r)
		svg := buildCartHalf(cartHalfConfig{
			name:    "mirix-cleaner",
			version: ver,
			lang:    "SwiftUI",
			accent:  cyan,
			langBG:  "#132638",
			desc1:   "Native macOS SwiftUI GUI for Mole CLI",
			desc2:   "Cleaner, disk analyzer & live monitor",
			stars:   r.StargazerCount,
			dateStr: dt,
			sprite:  spriteMirix,
			slotNum: "02",
		})
		if err := writeValidated(filepath.Join(assetsDir, "cart-mirix.svg"), svg); err != nil {
			return err
		}
	}

	if r, ok := byName["anime-kodik-parser"]; ok {
		ver, dt := latestStableRelease(r)
		svg := buildCartHalf(cartHalfConfig{
			name:    "anime-kodik-parser",
			version: ver,
			lang:    "TypeScript",
			accent:  mint,
			langBG:  "#132924",
			desc1:   "Lightweight parser for Kodik anime feeds",
			desc2:   "Typed extraction & catalog utilities",
			stars:   r.StargazerCount,
			dateStr: dt,
			sprite:  spriteKodik,
			slotNum: "03",
		})
		if err := writeValidated(filepath.Join(assetsDir, "cart-kodik.svg"), svg); err != nil {
			return err
		}
	}

	statsSVG := buildStatsSVG(
		cal.TotalContributions,
		cc.TotalCommitContributions,
		cc.TotalPullRequestContributions,
		totalReleases,
		len(repos),
		totalStars,
		last7Days,
		todayCount,
		weekdays,
		topLangs,
		otherDetail,
	)
	return writeValidated(filepath.Join(assetsDir, "indie-stats.svg"), statsSVG)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
