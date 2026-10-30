package listproblems

import (
	"fmt"
	"math/rand"
	"sort"
	"spacedrep/internal/state"
	"spacedrep/internal/storage"
	"spacedrep/models"
	"spacedrep/styles"

	tea "github.com/charmbracelet/bubbletea"
)

const pageSize = 20
const maxNameWidth = 50

type model struct {
	problems []*models.Problem
	cursor   int
	showAll  bool
	page     int
}

func InitialModel(problems []*models.Problem) model {
	return model{
		problems: problems,
		cursor:   0,
		showAll:  false,
		page:     0,
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 3 {
		return s[:max]
	}
	return s[:max-3] + "..."
}

// filtered + sorted full list
func (m model) visibleProblems() []*models.Problem {
	var visible []*models.Problem

	if m.showAll {
		visible = m.problems
	} else {
		visible = models.GetDueProblems(m.problems)
	}

	sort.Slice(visible, func(i, j int) bool {
		return visible[i].Tag < visible[j].Tag
	})

	return visible
}

// keep page valid
func (m *model) clampPage() {
	total := len(m.visibleProblems())

	if total == 0 {
		m.page = 0
		return
	}

	maxPage := (total - 1) / pageSize

	if m.page < 0 {
		m.page = 0
	}
	if m.page > maxPage {
		m.page = maxPage
	}
}

// slice for current page
func (m model) visiblePage() ([]*models.Problem, int) {
	visible := m.visibleProblems()

	start := m.page * pageSize
	if start > len(visible) {
		start = len(visible)
	}

	end := min(start+pageSize, len(visible))
	return visible[start:end], start
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {

	case tea.KeyMsg:

		visible := m.visibleProblems()

		switch msg.String() {

		case "q":
			return m, tea.Sequence(
				func() tea.Msg {
					_ = storage.CommitPush()
					return nil
				},
				func() tea.Msg {
					return tea.QuitMsg{}
				},
			)

		case "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "j":
			if m.cursor < len(visible)-1 {
				m.cursor++
			}

		case "h":
			if m.page > 0 {
				m.page--
				m.cursor = m.page * pageSize
			}

		case "l":
			maxPage := 0
			if len(visible) > 0 {
				maxPage = (len(visible) - 1) / pageSize
			}

			if m.page < maxPage {
				m.page++
				m.cursor = m.page * pageSize
			}

		case "g":
			m.cursor = m.page * pageSize

		case "G":
			visible := m.visibleProblems()
			start := m.page * pageSize
			end := min(start+pageSize, len(visible))

			if end > start {
				m.cursor = end - 1
			}

		case "t":
			m.showAll = !m.showAll
			m.page = 0
			m.cursor = 0

		case "r":
			if len(visible) > 0 {
				m.cursor = rand.Intn(len(visible))
				m.page = m.cursor / pageSize
			}

		case "enter":
			if len(visible) > 0 {
				return m, func() tea.Msg {
					return state.StateMsg{
						Screen: state.SolveProblem,
						Data:   visible[m.cursor],
					}
				}
			}

		case "e":
			if len(visible) > 0 {
				return m, func() tea.Msg {
					return state.StateMsg{
						Screen: state.EditProblem,
						Data:   visible[m.cursor],
					}
				}
			}

		case "d":
			if len(visible) > 0 {
				return m, func() tea.Msg {
					return state.StateMsg{
						Screen: state.DeleteProblem,
						Data:   visible[m.cursor],
					}
				}
			}

		case "a":
			return m, func() tea.Msg {
				return state.StateMsg{
					Screen: state.AddProblem,
				}
			}
		}
	}

	visible := m.visibleProblems()

	if len(visible) == 0 {
		m.cursor = 0
		m.page = 0
	} else if m.cursor >= len(visible) {
		m.cursor = len(visible) - 1
		m.page = m.cursor / pageSize
	}

	return m, nil
}

func (m model) View() string {
	visible := m.visibleProblems()
	page, offset := m.visiblePage()

	filter := "Due"
	if m.showAll {
		filter = "All"
	}

	total := len(visible)

	pageNum := 0
	pageCount := 0

	if total > 0 {
		pageNum = m.page + 1
		pageCount = (total + pageSize - 1) / pageSize
	}

	header := fmt.Sprintf("%s Problems (%d)", filter, total)

	if pageCount > 1 {
		header += fmt.Sprintf(" Page %d/%d", pageNum, pageCount)
	}

	s := styles.HeaderStyle.Render("Spaced Repetition") + "\n\n" +
		header + "\n\n"

	if total == 0 {
		s += styles.SuccessStyle.Render("All caught up!\n")
	} else {
		for i, p := range page {
			cursor := " "
			if offset+i == m.cursor {
				cursor = ">"
			}

			name := truncate(p.Name, maxNameWidth)

			s += fmt.Sprintf("%s %-50s %s\n",
				cursor,
				name,
				styles.TagStyle.Render("("+p.Tag+")"),
			)
		}
	}

	s += styles.HelpStyle.Render(
		"\nj/k move | h/l page | g top | G bottom | enter solve | a add | e edit | d delete | t toggle | r random | q quit",
	)

	return styles.Style.Render(s)
}
