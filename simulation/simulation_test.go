package simulation

import (
	"image/color"
	"strings"
	"testing"

	"github.com/charmbracelet/harmonica"
)

func at(x, y float64, char string) *Particle {
	return &Particle{
		Char:    char,
		Physics: harmonica.NewProjectile(harmonica.FPS(30), harmonica.Point{X: x, Y: y}, harmonica.Vector{}, harmonica.Vector{}),
	}
}

func TestRender(t *testing.T) {
	s := &System{
		Frame:     Frame{Width: 5, Height: 3},
		Particles: []*Particle{at(1, 0, "a"), at(2, 1, "b"), at(9, 0, "off screen")},
	}

	if got, want := s.Render(), " a   \n  b  \n     \n"; got != want {
		t.Errorf("Render() = %q, want %q", got, want)
	}
	if n := strings.Count(s.Render(), "\n"); n != 3 {
		t.Errorf("Render() has %d lines, want 3", n)
	}
}

func TestUpdateDropsParticlesOutsideTheFrame(t *testing.T) {
	s := &System{
		Frame:     Frame{Width: 10, Height: 10},
		Particles: []*Particle{at(2, 2, "in"), at(-1, 2, "left"), at(11, 2, "right"), at(2, 11, "below")},
	}

	s.Update()

	if len(s.Particles) != 1 || s.Particles[0].Char != "in" {
		t.Errorf("Update() left %d particles, want only the one inside", len(s.Particles))
	}
}

func TestShootingParticleExplodesWhenItSlows(t *testing.T) {
	exploded := false
	p := at(5, 5, "^")
	p.Shooting = true
	p.ExplosionCall = func(_ color.Color, x, y float64, w, h int) []*Particle {
		exploded = true
		return []*Particle{at(x, y, "*")}
	}
	s := &System{Frame: Frame{Width: 10, Height: 10}, Particles: []*Particle{p}}

	s.Update()

	if !exploded {
		t.Error("the explosion was not called")
	}
	if len(s.Particles) != 1 || s.Particles[0].Char != "*" {
		t.Errorf("want the shooting particle replaced by its explosion, got %d particles", len(s.Particles))
	}
}
