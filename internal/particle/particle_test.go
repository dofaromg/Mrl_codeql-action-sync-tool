package particle

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewParticle(t *testing.T) {
	data := map[string]string{"key": "value"}
	particle := NewParticle("test-id", "test-type", data)

	require.Equal(t, "test-id", particle.ID)
	require.Equal(t, "test-type", particle.Type)
	require.Equal(t, data, particle.Data)
	require.False(t, particle.CreatedAt.IsZero())
}

func TestTransformSuccess(t *testing.T) {
	particles := []Particle{
		{ID: "p1", Type: "type1", Data: map[string]string{"key1": "value1"}},
		{ID: "p2", Type: "type2", Data: map[string]string{"key2": "value2"}},
	}

	config := TransformConfig{
		PackageName:    "test-package",
		PackageVersion: "2.0.0",
	}

	pkg, err := Transform(particles, config)

	require.NoError(t, err)
	require.Equal(t, "test-package", pkg.Name)
	require.Equal(t, "2.0.0", pkg.Version)
	require.Len(t, pkg.Particles, 2)
	require.False(t, pkg.CombinedAt.IsZero())
}

func TestTransformEmptyParticles(t *testing.T) {
	config := TransformConfig{
		PackageName:    "test-package",
		PackageVersion: "1.0.0",
	}

	_, err := Transform([]Particle{}, config)

	require.Error(t, err)
	require.Contains(t, err.Error(), "cannot transform empty particle collection")
}

func TestTransformMissingPackageName(t *testing.T) {
	particles := []Particle{
		{ID: "p1", Type: "type1", Data: map[string]string{}},
	}

	config := TransformConfig{
		PackageVersion: "1.0.0",
	}

	_, err := Transform(particles, config)

	require.Error(t, err)
	require.Contains(t, err.Error(), "package name is required")
}

func TestTransformDefaultVersion(t *testing.T) {
	particles := []Particle{
		{ID: "p1", Type: "type1", Data: map[string]string{}},
	}

	config := TransformConfig{
		PackageName: "test-package",
	}

	pkg, err := Transform(particles, config)

	require.NoError(t, err)
	require.Equal(t, "1.0.0", pkg.Version)
}

func TestParseParticle(t *testing.T) {
	json := `{"id": "test-id", "type": "test-type", "data": {"key": "value"}}`

	particle, err := ParseParticle(json)

	require.NoError(t, err)
	require.Equal(t, "test-id", particle.ID)
	require.Equal(t, "test-type", particle.Type)
	require.Equal(t, "value", particle.Data["key"])
}

func TestParseParticleInvalidJSON(t *testing.T) {
	_, err := ParseParticle("{invalid")

	require.Error(t, err)
	require.Contains(t, err.Error(), "error parsing particle from JSON")
}

func TestParseParticleMissingID(t *testing.T) {
	json := `{"type": "test-type", "data": {}}`

	_, err := ParseParticle(json)

	require.Error(t, err)
	require.Contains(t, err.Error(), "particle ID is required")
}

func TestSystemPackageToJSON(t *testing.T) {
	pkg := &SystemPackage{
		Name:    "test-package",
		Version: "1.0.0",
		Particles: []Particle{
			{ID: "p1", Type: "type1", Data: map[string]string{"key": "value"}},
		},
	}

	jsonStr, err := pkg.ToJSON()

	require.NoError(t, err)
	require.Contains(t, jsonStr, "test-package")
	require.Contains(t, jsonStr, "1.0.0")
}

func TestCombineWithSystem(t *testing.T) {
	pkg := &SystemPackage{
		Name:    "test-package",
		Version: "1.0.0",
		Particles: []Particle{
			{ID: "p1", Type: "type1", Data: map[string]string{}},
		},
	}

	systemData := map[string]string{"system-key": "system-value"}

	combined, err := pkg.CombineWithSystem(systemData)

	require.NoError(t, err)
	require.Len(t, combined.Particles, 2)
	require.Equal(t, "system-integration", combined.Particles[1].ID)
	require.Equal(t, "integration", combined.Particles[1].Type)
	require.Equal(t, "system-value", combined.Particles[1].Data["system-key"])
}

func TestCombineWithSystemNilData(t *testing.T) {
	pkg := &SystemPackage{
		Name:    "test-package",
		Version: "1.0.0",
		Particles: []Particle{
			{ID: "p1", Type: "type1", Data: map[string]string{}},
		},
	}

	_, err := pkg.CombineWithSystem(nil)

	require.Error(t, err)
	require.Contains(t, err.Error(), "system data cannot be nil")
}

func TestGetParticleCount(t *testing.T) {
	pkg := &SystemPackage{
		Particles: []Particle{
			{ID: "p1"},
			{ID: "p2"},
			{ID: "p3"},
		},
	}

	count := pkg.GetParticleCount()

	require.Equal(t, 3, count)
}

func TestGetParticleByID(t *testing.T) {
	pkg := &SystemPackage{
		Particles: []Particle{
			{ID: "p1", Type: "type1"},
			{ID: "p2", Type: "type2"},
		},
	}

	particle := pkg.GetParticleByID("p2")

	require.NotNil(t, particle)
	require.Equal(t, "p2", particle.ID)
	require.Equal(t, "type2", particle.Type)
}

func TestGetParticleByIDNotFound(t *testing.T) {
	pkg := &SystemPackage{
		Particles: []Particle{
			{ID: "p1"},
		},
	}

	particle := pkg.GetParticleByID("nonexistent")

	require.Nil(t, particle)
}
