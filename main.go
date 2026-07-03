package main

import (
	"fmt"

	"spacedrep/internal/state"
	"spacedrep/internal/storage"
	"spacedrep/models"
	"spacedrep/screens/addproblem"
	"spacedrep/screens/deleteproblem"
	"spacedrep/screens/editproblem"
	"spacedrep/screens/listproblems"
	"spacedrep/screens/solveproblem"
	"spacedrep/screens/start"

	tea "github.com/charmbracelet/bubbletea"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

type model struct {
	current  tea.Model
	config   *models.Config
	problems []*models.Problem
}

func initialModel(config *models.Config, problems []*models.Problem) model {
	var current tea.Model

	if config.RepoURL == "" {
		current = start.InitialModel(config)
	} else {
		current = listproblems.InitialModel(problems)
	}

	return model{
		current:  current,
		config:   config,
		problems: problems,
	}
}

func (m model) Init() tea.Cmd {
	if m.config.RepoURL == "" {
		return nil
	}
	return syncRepoCmd(m.config.RepoURL)
}

type repoSyncedMsg struct {
	err error
}

func syncRepoCmd(url string) tea.Cmd {
	return func() tea.Msg {
		err := storage.SyncRepo(url)
		return repoSyncedMsg{err: err}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case state.StateMsg:
		switch msg.Screen {

		case state.AddProblem:
			m.current = addproblem.InitialModel()
			return m, m.current.Init()

		case state.ListProblems:
			problems, err := storage.LoadProblems()
			if err != nil {
				return m, nil
			}

			m.problems = problems
			if msg.Data != nil {
				if p, ok := msg.Data.(*models.Problem); ok {
					m.problems = append(m.problems, p)
					check(storage.SaveProblems(m.problems))
				}
			}

			m.current = listproblems.InitialModel(m.problems)
			return m, m.current.Init()

		case state.SolveProblem:
			p := msg.Data.(*models.Problem)
			m.current = solveproblem.InitialModel(m.problems, p)
			return m, m.current.Init()

		case state.EditProblem:
			p := msg.Data.(*models.Problem)
			m.current = editproblem.InitialModel(m.problems, p)
			return m, m.current.Init()

		case state.DeleteProblem:
			p := msg.Data.(*models.Problem)
			m.current = deleteproblem.InitialModel(m.problems, p)
			return m, m.current.Init()

		case state.Start:
			m.current = start.InitialModel(m.config)
			return m, m.current.Init()
		}

	case repoSyncedMsg:
		if msg.err != nil {
			return m, nil
		}

		problems, _ := storage.LoadProblems()
		m.problems = problems
		m.current = listproblems.InitialModel(m.problems)
		return m, m.current.Init()
	}

	var cmd tea.Cmd
	m.current, cmd = m.current.Update(msg)
	return m, cmd
}

func (m model) View() string {
	return m.current.View()
}

func main() {
	config, err := storage.LoadConfig()
	check(err)

	problems, err := storage.LoadProblems()
	check(err)

	p := tea.NewProgram(
		initialModel(config, problems),
		tea.WithAltScreen(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error starting program: %v\n", err)
	}
}
