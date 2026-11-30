// Package native is the Go side of the ReasonR module Geo (compiler plan
// 0030): distances, bearings and polygons on a spherical Earth.
//
// A binary links the module by importing the package: a distribution's
// manifest lists it among its plugins, or reasonr-build --host builds it
// as a plugin.
package native

import (
	"errors"
	"math"

	reasonr "github.com/tycheg/reasonr-compiler"
)

// EarthKm is the mean radius of the Earth in kilometers.
const EarthKm = 6371.0088

func init() {
	reasonr.RegisterNative("Geo.distanceKm", func(_ *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		return reasonr.Float(DistanceKm(x[0].Float(), x[1].Float(), x[2].Float(), x[3].Float())), nil
	})
	reasonr.RegisterNative("Geo.bearing", func(_ *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		return reasonr.Float(Bearing(x[0].Float(), x[1].Float(), x[2].Float(), x[3].Float())), nil
	})
	reasonr.RegisterNative("Geo.contains", func(a *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		lats, lons, err := polygon(a, x[0], x[1])
		if err != nil {
			return reasonr.None, err
		}
		return reasonr.Bool(Contains(lats, lons, x[2].Float(), x[3].Float())), nil
	})
	reasonr.RegisterNative("Geo.areaKm2", func(a *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		lats, lons, err := polygon(a, x[0], x[1])
		if err != nil {
			return reasonr.None, err
		}
		return reasonr.Float(AreaKm2(lats, lons)), nil
	})
}

func polygon(a *reasonr.Arena, latsV, lonsV reasonr.Value) ([]float64, []float64, error) {
	ls, ns := a.Elems(latsV), a.Elems(lonsV)
	if len(ls) != len(ns) || len(ls) < 3 {
		return nil, nil, errors.New("geo: a polygon is at least 3 points, as lats and lons of one length")
	}
	lats, lons := make([]float64, len(ls)), make([]float64, len(ns))
	for i := range ls {
		lats[i], lons[i] = ls[i].Float(), ns[i].Float()
	}
	return lats, lons, nil
}

const rad = math.Pi / 180

// DistanceKm is the great-circle distance between two points in kilometers.
func DistanceKm(lat1, lon1, lat2, lon2 float64) float64 {
	dLat, dLon := (lat2-lat1)*rad, (lon2-lon1)*rad
	h := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	return 2 * EarthKm * math.Asin(math.Min(1, math.Sqrt(h)))
}

// Bearing is the initial bearing from the first point to the second in
// degrees, 0 to 360 clockwise from north.
func Bearing(lat1, lon1, lat2, lon2 float64) float64 {
	y := math.Sin((lon2-lon1)*rad) * math.Cos(lat2*rad)
	x := math.Cos(lat1*rad)*math.Sin(lat2*rad) - math.Sin(lat1*rad)*math.Cos(lat2*rad)*math.Cos((lon2-lon1)*rad)
	return math.Mod(math.Atan2(y, x)/rad+360, 360)
}

// Contains reports whether the polygon contains the point, by the even-odd
// rule over latitude and longitude; a polygon does not cross the
// antimeridian.
func Contains(lats, lons []float64, lat, lon float64) bool {
	in := false
	for i, j := 0, len(lats)-1; i < len(lats); j, i = i, i+1 {
		if (lats[i] > lat) != (lats[j] > lat) &&
			lon < (lons[j]-lons[i])*(lat-lats[i])/(lats[j]-lats[i])+lons[i] {
			in = !in
		}
	}
	return in
}

// AreaKm2 is the area of the polygon in square kilometers on a sphere.
func AreaKm2(lats, lons []float64) float64 {
	sum := 0.0
	for i := range lats {
		j := (i + 1) % len(lats)
		sum += (lons[j] - lons[i]) * rad * (2 + math.Sin(lats[i]*rad) + math.Sin(lats[j]*rad))
	}
	return math.Abs(sum) * EarthKm * EarthKm / 2
}
