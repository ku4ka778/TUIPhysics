package main

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"os"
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

const (
    width = 30
    height = 10
)

func initialModel() Model {
	return Model {
		gravity: 9.81,
		paused: false,
		particles: []Particle{
            {    
                X:  10,
                Y:  5,
                VX: 0,
                VY: 0,
            },
        },
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	
	case tea.KeyPressMsg:
        switch msg.String()	{

        case "ctrl+c", "q":
            return m, tea.Quit
        case "p", "P":
            m.paused = !m.paused  
            return m, nil
        }
	
	}
	return m, nil
}

func (m Model) View() tea.View {
    particle := m.particles[0]
    
    s := "SIMULATION\n"

    for y := 0; y < height; y++ {
        for x:=0; x < width; x++ {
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
            if x == int(particle.X) && y == int(particle.Y) {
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
