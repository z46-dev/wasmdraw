package shaders

import _ "embed"

var (
	//go:embed fullscreen.vert
	FullscreenVertex string

	//go:embed fullscreen.frag
	FullscreenFragment string

	//go:embed path.vert
	PathVertex string

	//go:embed color.frag
	ColorFragment string

	//go:embed particle.vert
	ParticleVertex string

	//go:embed particle.frag
	ParticleFragment string

	//go:embed swarm.vert
	SwarmVertex string

	//go:embed cube.vert
	CubeVertex string

	//go:embed cube.frag
	CubeFragment string

	//go:embed pyramid.vert
	PyramidVertex string

	//go:embed pyramid.frag
	PyramidFragment string

	//go:embed solar.vert
	SolarVertex string

	//go:embed solar.frag
	SolarFragment string

	//go:embed orbit.vert
	OrbitVertex string

	//go:embed orbit.frag
	OrbitFragment string

	//go:embed procedural.vert
	ProceduralVertex string

	//go:embed procedural.frag
	ProceduralFragment string

	//go:embed glb.vert
	GLBVertex string

	//go:embed glb.frag
	GLBFragment string
)
