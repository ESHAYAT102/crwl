package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/chromedp/chromedp"
)

var tokenPattern = regexp.MustCompile(`[a-zA-Z0-9]+`)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	successStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	errorStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
	mutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

type scrapeResult struct {
	words []string
	err   error
}

type model struct {
	spinner spinner.Model
	url     string
	output  string
	min     int
	result  *scrapeResult
}

func main() {
	target := flag.String("u", "", "URL to crawl (required)")
	output := flag.String("o", "wordlist.txt", "output wordlist path")
	minimum := flag.Int("m", 5, "minimum word length")
	flag.Parse()
	*target = normalizeURL(*target)

	if err := validateFlags(*target, *minimum); err != nil {
		fmt.Fprintln(os.Stderr, errorStyle.Render("Error: "+err.Error()))
		flag.PrintDefaults()
		os.Exit(2)
	}

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	p := tea.NewProgram(model{spinner: s, url: *target, output: *output, min: *minimum})
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, errorStyle.Render("Error: "+err.Error()))
		os.Exit(1)
	}
}

func normalizeURL(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL != "" && !strings.Contains(rawURL, "://") {
		return "https://" + rawURL
	}
	return rawURL
}

func validateFlags(rawURL string, minimum int) error {
	if strings.TrimSpace(rawURL) == "" {
		return errors.New("-u/--url is required")
	}
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return errors.New("URL must be a valid http or https address")
	}
	if minimum < 1 {
		return errors.New("minimum word length must be at least 1")
	}
	return nil
}

func (m model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, scrapeAndWrite(m.url, m.output, m.min))
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case scrapeResult:
		m.result = &msg
		return m, tea.Quit
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	if m.result == nil {
		return titleStyle.Render("CRAWL") + "\n\n" + m.spinner.View() + " Rendering " + m.url + "...\n" + mutedStyle.Render("Executing JavaScript and extracting visible text") + "\n"
	}
	if m.result.err != nil {
		return titleStyle.Render("CRAWL") + "\n\n" + errorStyle.Render("Failed: "+m.result.err.Error()) + "\n"
	}
	return titleStyle.Render("CRAWL") + "\n\n" + successStyle.Render(fmt.Sprintf("Wrote %d unique words to %s", len(m.result.words), m.output)) + "\n"
}

func scrapeAndWrite(target, output string, minimum int) tea.Cmd {
	return func() tea.Msg {
		words, err := scrape(context.Background(), target, minimum)
		if err == nil {
			err = writeWords(output, words)
		}
		return scrapeResult{words: words, err: err}
	}
}

func scrape(parent context.Context, target string, minimum int) ([]string, error) {
	ctx, cancel := chromedp.NewContext(parent)
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var text string
	err := chromedp.Run(ctx,
		chromedp.Navigate(target),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(2*time.Second),
		chromedp.Evaluate(`document.body.innerText`, &text),
	)
	if err != nil {
		return nil, fmt.Errorf("rendering page: %w", err)
	}
	return extractWords(text, minimum), nil
}

func extractWords(text string, minimum int) []string {
	seen := make(map[string]struct{})
	for _, token := range tokenPattern.FindAllString(text, -1) {
		word := strings.ToLower(token)
		if len(word) >= minimum {
			seen[word] = struct{}{}
		}
	}
	words := make([]string, 0, len(seen))
	for word := range seen {
		words = append(words, word)
	}
	sort.Strings(words)
	return words
}

func writeWords(path string, words []string) error {
	data := []byte(strings.Join(words, "\n") + "\n")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing output: %w", err)
	}
	return nil
}
