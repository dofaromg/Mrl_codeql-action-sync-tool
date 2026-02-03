// Package particle provides a transformation system for converting
// individual data particles into system packages that can be combined
// with the main system.
package particle

import (
	"encoding/json"
	"time"

	"github.com/pkg/errors"
)

// Particle represents a single unit of data that can be transformed
// into a system package component.
type Particle struct {
	ID        string            `json:"id"`
	Type      string            `json:"type"`
	Data      map[string]string `json:"data"`
	CreatedAt time.Time         `json:"created_at"`
}

// SystemPackage represents a collection of particles that have been
// transformed and combined into a cohesive system component.
type SystemPackage struct {
	Name       string     `json:"name"`
	Version    string     `json:"version"`
	Particles  []Particle `json:"particles"`
	CombinedAt time.Time  `json:"combined_at"`
}

// TransformConfig holds configuration for particle transformation.
type TransformConfig struct {
	PackageName    string
	PackageVersion string
}

// NewParticle creates a new particle with the given ID, type, and data.
func NewParticle(id, particleType string, data map[string]string) *Particle {
	return &Particle{
		ID:        id,
		Type:      particleType,
		Data:      data,
		CreatedAt: time.Now(),
	}
}

// Transform converts a collection of particles into a system package
// based on the provided configuration.
func Transform(particles []Particle, config TransformConfig) (*SystemPackage, error) {
	if len(particles) == 0 {
		return nil, errors.New("cannot transform empty particle collection")
	}

	if config.PackageName == "" {
		return nil, errors.New("package name is required for transformation")
	}

	if config.PackageVersion == "" {
		config.PackageVersion = "1.0.0"
	}

	return &SystemPackage{
		Name:       config.PackageName,
		Version:    config.PackageVersion,
		Particles:  particles,
		CombinedAt: time.Now(),
	}, nil
}

// ParseParticle parses a JSON string into a Particle.
func ParseParticle(content string) (*Particle, error) {
	var particle Particle
	err := json.Unmarshal([]byte(content), &particle)
	if err != nil {
		return nil, errors.Wrap(err, "error parsing particle from JSON")
	}

	if particle.ID == "" {
		return nil, errors.New("particle ID is required")
	}

	return &particle, nil
}

// ToJSON converts a SystemPackage to its JSON representation.
func (sp *SystemPackage) ToJSON() (string, error) {
	data, err := json.Marshal(sp)
	if err != nil {
		return "", errors.Wrap(err, "error converting system package to JSON")
	}
	return string(data), nil
}

// CombineWithSystem integrates the system package with additional system data.
func (sp *SystemPackage) CombineWithSystem(systemData map[string]string) (*SystemPackage, error) {
	if systemData == nil {
		return nil, errors.New("system data cannot be nil")
	}

	// Create a system integration particle
	integrationParticle := Particle{
		ID:        "system-integration",
		Type:      "integration",
		Data:      systemData,
		CreatedAt: time.Now(),
	}

	// Add the integration particle to the package
	combinedParticles := append(sp.Particles, integrationParticle)

	return &SystemPackage{
		Name:       sp.Name,
		Version:    sp.Version,
		Particles:  combinedParticles,
		CombinedAt: time.Now(),
	}, nil
}

// GetParticleCount returns the number of particles in the system package.
func (sp *SystemPackage) GetParticleCount() int {
	return len(sp.Particles)
}

// GetParticleByID returns a particle by its ID, or nil if not found.
func (sp *SystemPackage) GetParticleByID(id string) *Particle {
	for i, p := range sp.Particles {
		if p.ID == id {
			return &sp.Particles[i]
		}
	}
	return nil
}
