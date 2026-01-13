package main

import (
	"math"
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Particle struct {
	Position rl.Vector2
	Velocity rl.Vector2
	Radius   float32
	Mass     float32
	Color    rl.Color
}

func main() {
	screenWidth := int32(800)
	screenHeight := int32(600)

	rl.InitWindow(screenWidth, screenHeight, "Elastic Collision Simulation")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	particles := []Particle{}
	for i := 0; i < 50; i++ {
		particles = append(particles, Particle{
			Position: rl.NewVector2(float32(rand.Intn(int(screenWidth))), float32(rand.Intn(int(screenHeight)))),
			Velocity: rl.NewVector2(float32(rand.Intn(10)-5), float32(rand.Intn(10)-5)),
			Radius:   float32(rand.Intn(20) + 10),
			Mass:     float32(rand.Intn(20) + 10),
			Color:    rl.NewColor(uint8(rand.Intn(256)), uint8(rand.Intn(256)), uint8(rand.Intn(256)), 255),
		})
	}

	for !rl.WindowShouldClose() {
		for i := range particles {
			particles[i].Position = rl.Vector2Add(particles[i].Position, particles[i].Velocity)

			if particles[i].Position.X-particles[i].Radius < 0 {
				particles[i].Position.X = particles[i].Radius
				particles[i].Velocity.X *= -1
			}
			if particles[i].Position.X+particles[i].Radius > float32(screenWidth) {
				particles[i].Position.X = float32(screenWidth) - particles[i].Radius
				particles[i].Velocity.X *= -1
			}
			if particles[i].Position.Y-particles[i].Radius < 0 {
				particles[i].Position.Y = particles[i].Radius
				particles[i].Velocity.Y *= -1
			}
			if particles[i].Position.Y+particles[i].Radius > float32(screenHeight) {
				particles[i].Position.Y = float32(screenHeight) - particles[i].Radius
				particles[i].Velocity.Y *= -1
			}
		}

		for i := 0; i < len(particles); i++ {
			for j := i + 1; j < len(particles); j++ {
				p1 := &particles[i]
				p2 := &particles[j]

				dx := p2.Position.X - p1.Position.X
				dy := p2.Position.Y - p1.Position.Y
				dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))

				if dist < p1.Radius+p2.Radius {
					normalX := dx / dist
					normalY := dy / dist

					overlap := (p1.Radius + p2.Radius) - dist
					p1.Position.X -= overlap * normalX * 0.5
					p1.Position.Y -= overlap * normalY * 0.5
					p2.Position.X += overlap * normalX * 0.5
					p2.Position.Y += overlap * normalY * 0.5

					kx := p1.Velocity.X - p2.Velocity.X
					ky := p1.Velocity.Y - p2.Velocity.Y
					p := 2.0 * (normalX*kx + normalY*ky) / (p1.Mass + p2.Mass)

					p1.Velocity.X -= p * p2.Mass * normalX
					p1.Velocity.Y -= p * p2.Mass * normalY
					p2.Velocity.X += p * p1.Mass * normalX
					p2.Velocity.Y += p * p1.Mass * normalY
				}
			}
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.Black)

		for _, p := range particles {
			rl.DrawCircleV(p.Position, p.Radius, p.Color)
		}

		rl.DrawFPS(10, 10)
		rl.EndDrawing()
	}
}
