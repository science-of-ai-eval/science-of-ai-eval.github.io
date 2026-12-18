// Package content loads the workshop's YAML and Markdown sources into typed
// structs that the templates render.
package content

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// AoE ("Anywhere on Earth", UTC-12) is the conventional deadline timezone for
// AI venues. Dates without an explicit time are treated as 23:59 AoE.
var AoE = time.FixedZone("AoE", -12*60*60)

type Site struct {
	Title        string       `yaml:"title"`
	ShortTitle   string       `yaml:"short_title"`
	Edition      string       `yaml:"edition"`
	Tagline      string       `yaml:"tagline"`
	AboutHeading string       `yaml:"about_heading"`
	Description  string       `yaml:"description"`
	Conference   Conference   `yaml:"conference"`
	Date         string       `yaml:"date"`
	Venue        string       `yaml:"venue"`
	Room         string       `yaml:"room"`
	Email        string       `yaml:"email"`
	SubmitURL    string       `yaml:"submit_url"`
	SubmitLabel  string       `yaml:"submit_label"` // button text, e.g. "Submit via EasyChair"
	OnlineURL    string       `yaml:"online_url"`
	CanonicalURL string       `yaml:"canonical_url"`
	Sections     []NavSection `yaml:"sections"`
	Pages        []NavPage    `yaml:"pages"`
}

type Conference struct {
	Name string `yaml:"name"`
	Full string `yaml:"full"`
	URL  string `yaml:"url"`
}

type NavSection struct {
	ID    string `yaml:"id"`
	Label string `yaml:"label"`
	Nav   *bool  `yaml:"nav"` // defaults to true
}

func (n NavSection) InNav() bool { return n.Nav == nil || *n.Nav }

type NavPage struct {
	Label string `yaml:"label"`
	URL   string `yaml:"url"`
}

type Link struct {
	Label string `yaml:"label"`
	URL   string `yaml:"url"`
	Icon  string `yaml:"icon"` // Bootstrap Icons name, e.g. "github"
}

type ImportantDate struct {
	Label    string `yaml:"label"`
	Date     string `yaml:"date"`     // YYYY-MM-DD or "TBD"
	Time     string `yaml:"time"`     // optional HH:MM, AoE
	Original string `yaml:"original"` // optional pre-extension date, shown struck through
	Display  string `yaml:"display"`  // optional text shown instead of the date, e.g. "Feb 22 or 23, 2027"
	Note     string `yaml:"note"`
	Event    bool   `yaml:"event"` // the workshop day itself (not a deadline)

	At         time.Time `yaml:"-"`
	OriginalAt time.Time `yaml:"-"`
}

func (d ImportantDate) Known() bool { return !d.At.IsZero() }

type Person struct {
	Name        string `yaml:"name"`
	Affiliation string `yaml:"affiliation"`
	Photo       string `yaml:"photo"` // relative path under static/, optional
	URL         string `yaml:"url"`
	Email       string `yaml:"email"` // optional; shown on organizer cards
	Role        string `yaml:"role"`
	Bio         string `yaml:"bio"` // Markdown
	Talk        string `yaml:"talk"`
	Abstract    string `yaml:"abstract"` // Markdown
	Links       []Link `yaml:"links"`
	Confirmed   *bool  `yaml:"confirmed"`
}

func (p Person) IsConfirmed() bool { return p.Confirmed == nil || *p.Confirmed }

type Session struct {
	Time    string `yaml:"time"`
	End     string `yaml:"end"`
	Title   string `yaml:"title"`
	Speaker string `yaml:"speaker"`
	Kind    string `yaml:"kind"` // talk | panel | break | poster | opening | contributed
	Block   string `yaml:"block"`
	Note    string `yaml:"note"`
}

type ScheduleBlock struct {
	Name     string
	Sessions []Session
}

type Paper struct {
	Title      string   `yaml:"title"`
	Authors    []string `yaml:"authors"`
	PDF        string   `yaml:"pdf"`
	OpenReview string   `yaml:"openreview"`
	Poster     string   `yaml:"poster"`
	Tags       []string `yaml:"tags"`
	Award      string   `yaml:"award"`
	Track      string   `yaml:"track"` // e.g. "Oral", "Poster"
}

type Topic struct {
	Title string `yaml:"title"`
	Text  string `yaml:"text"`
}

type CFP struct {
	Topics []Topic `yaml:"topics"`
}

// Content is everything the templates see.
type Content struct {
	Site       Site
	Dates      []ImportantDate
	Speakers   []Person
	Organizers []Person
	Schedule   []ScheduleBlock
	Papers     []Paper
	PaperTags  []string
	CFP        CFP

	About         string // Markdown
	CFPIntro      string // Markdown, shown above the topic cards
	CFPDetails    string // Markdown, shown below the topic cards
	Submission    string // Markdown
	SpeakersIntro string // Markdown
	Support       string // Markdown
}

// Load reads every source file from dir.
func Load(dir string) (*Content, error) {
	c := &Content{}
	var sessions []Session

	yamls := []struct {
		file string
		dst  any
	}{
		{"site.yaml", &c.Site},
		{"dates.yaml", &c.Dates},
		{"speakers.yaml", &c.Speakers},
		{"organizers.yaml", &c.Organizers},
		{"schedule.yaml", &sessions},
		{"papers.yaml", &c.Papers},
		{"cfp.yaml", &c.CFP},
	}
	for _, y := range yamls {
		if err := readYAML(filepath.Join(dir, y.file), y.dst); err != nil {
			return nil, err
		}
	}

	mds := []struct {
		file string
		dst  *string
	}{
		{"about.md", &c.About},
		{"cfp.md", &c.CFPIntro},
		{"cfp_details.md", &c.CFPDetails},
		{"submission.md", &c.Submission},
		{"speakers.md", &c.SpeakersIntro},
		{"support.md", &c.Support},
	}
	for _, m := range mds {
		b, err := os.ReadFile(filepath.Join(dir, m.file))
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		*m.dst = string(b)
	}

	for i := range c.Dates {
		d := &c.Dates[i]
		var err error
		if d.At, err = parseDate(d.Date, d.Time); err != nil {
			return nil, fmt.Errorf("dates.yaml: %q: date: %w", d.Label, err)
		}
		if d.OriginalAt, err = parseDate(d.Original, d.Time); err != nil {
			return nil, fmt.Errorf("dates.yaml: %q: original: %w", d.Label, err)
		}
	}

	c.Schedule = groupSessions(sessions)
	c.PaperTags = collectTags(c.Papers)
	return c, nil
}

// readYAML decodes path into dst, rejecting unknown fields so typos surface
// as errors instead of silently vanishing from the page. A missing file is
// treated as empty.
func readYAML(path string, dst any) error {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return nil
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return nil
}

func parseDate(date, clock string) (time.Time, error) {
	date = strings.TrimSpace(date)
	if date == "" || strings.EqualFold(date, "tbd") {
		return time.Time{}, nil
	}
	if clock == "" {
		clock = "23:59"
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", date+" "+clock, AoE)
	if err != nil {
		return time.Time{}, fmt.Errorf("want YYYY-MM-DD (and optional time HH:MM), got %q", date)
	}
	return t, nil
}

func groupSessions(sessions []Session) []ScheduleBlock {
	var blocks []ScheduleBlock
	index := map[string]int{}
	for _, s := range sessions {
		i, ok := index[s.Block]
		if !ok {
			i = len(blocks)
			index[s.Block] = i
			blocks = append(blocks, ScheduleBlock{Name: s.Block})
		}
		blocks[i].Sessions = append(blocks[i].Sessions, s)
	}
	return blocks
}

func collectTags(papers []Paper) []string {
	seen := map[string]bool{}
	var tags []string
	for _, p := range papers {
		for _, t := range p.Tags {
			if !seen[t] {
				seen[t] = true
				tags = append(tags, t)
			}
		}
	}
	sort.Strings(tags)
	return tags
}
