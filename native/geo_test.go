package native

import (
	"bytes"
	"context"
	"math"
	"testing"

	"github.com/tycheg/reasonr-engine/server"
)

// TestFunctions: known distances, bearings, containment and areas.
func TestFunctions(t *testing.T) {
	near := func(got, want, tol float64) bool { return math.Abs(got-want) <= tol }
	if d := DistanceKm(51.5007, -0.1246, 40.6892, -74.0445); !near(d, 5574.8, 1) {
		t.Errorf("London to New York: %.1f km", d)
	}
	if b := Bearing(0, 0, 1, 0); !near(b, 0, 1e-9) {
		t.Errorf("due north: %f", b)
	}
	if b := Bearing(0, 0, 0, 1); !near(b, 90, 1e-9) {
		t.Errorf("due east: %f", b)
	}
	lats, lons := []float64{0, 0, 1, 1}, []float64{0, 1, 1, 0}
	if !Contains(lats, lons, 0.5, 0.5) || Contains(lats, lons, 1.5, 0.5) {
		t.Error("contains")
	}
	// A 1°×1° square at the equator is about 12364 km².
	if a := AreaKm2(lats, lons); !near(a, 12364, 15) {
		t.Errorf("area: %.0f km²", a)
	}
}

// TestModel: a project with the module runs its tests on reasonrd with
// the package linked.
func TestModel(t *testing.T) {
	var out, errs bytes.Buffer
	if code := server.Run(context.Background(), []string{"test", "../testdata/zones"}, &out, &errs); code != 0 {
		t.Fatalf("reasonrd test: %d\n%s%s", code, out.String(), errs.String())
	}
}
