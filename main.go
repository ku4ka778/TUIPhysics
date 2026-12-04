package main

import (
		tea "github.com/charmbracelet/bubbletea/v2"
)

type Model struct {
    gravity  float64
    paused   bool
	particles []Particle
}

type Particle struct {
    X  float64
    Y  float64
    VX float64
    VY float64
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

func (m Model) View() tea.View {
	return nil
}

