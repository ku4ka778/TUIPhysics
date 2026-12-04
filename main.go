package main

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"os"
	"time"
)

type Model struct {
	gravity   float64
	paused    bool
	particles []Particle
}

type TickMsg time.Time

type Particle struct {
	X  float64
	Y  float64
	VX float64
	VY float64
}

const (
	width  = 30
	height = 10
)

func initialModel() Model {
	return Model{
		gravity: 9.81,
		paused:  false,
		particles: []Particle{
			{
				X:  10,
				Y:  5,
				VX: 0,
				VY: 0,
			},
			{
				X:  12,
				Y:  3,
				VX: 0,
				VY: 0,
			},
            {
				X:  12,
				Y:  1,
				VX: 0,
				VY: 0,
			},
			{
				X:  14,
				Y:  7,
				VX: 0,
				VY: 0,
			},
		},
	}
}

func updatePhysics(m *Model, dt float64) {
	for i := range m.particles {
		particle := &m.particles[i]
		if particle.Y >= height - 2 {
			particle.Y = height - 2
			particle.VY = 0
			continue
		}
		particle.VY = particle.VY + m.gravity*dt
		particle.Y = particle.Y + particle.VY*dt
	}
}

func tick() tea.Cmd {
	return tea.Tick(time.Second/60, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

func (m Model) Init() tea.Cmd {
	return tick()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyPressMsg:
		switch msg.String() {

		case "ctrl+c", "q":
			return m, tea.Quit
		case "p", "P":
			m.paused = !m.paused
			return m, nil
		}
    case TickMsg:
        if !m.paused {
            updatePhysics(&m, 1.0/60.0)
        }
        return m,tick()    

	}
	return m, nil
}

func (m Model) View() tea.View {
	s := "SIMULATION\n"
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if y == 0 {
				s += "="
				continue
			} else if y == height-1 {
				s += "="
				continue
			}

			if x == 0 {
				s += "|"
				continue
			} else if x == width-1 {
				s += "|"
				continue
			}

			isChecked := false

			for i := range m.particles {
				particle := m.particles[i]
				if x == int(particle.X) && y == int(particle.Y) {
					isChecked = true
					break
				}
			}

			if isChecked {
				s += "o"
			} else {
				s += " "
			}
		}
		s += "\n"
	}

	s += fmt.Sprintf("Particles: %d\n", len(m.particles))

	if m.paused {
		s += "Paused('P' to resume)\n"
	} else {
		s += "Running('P' to pause)\n"
	}

	s += "\nPress Q to quit\n"

	v := tea.NewView(s)
	v.AltScreen = true

	return v
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error: ", err)
		os.Exit(1)
	}
}
