# reasonr-geo

A ReasonR module: distances, bearings and polygons on the Earth.

```rr
query(admin) Covers(zoneId Zone.Id, lat float, lon float) Check
  let z = [zoneId]
  if z == none
    return Check(inside: false)
  return Check(inside: Geo.contains(lats: z.lats, lons: z.lons, lat: lat, lon: lon))
```

The declarations are in `src/contexts/Geo/geo.rr`:

| Function | Result |
|---|---|
| `distanceKm(lat1, lon1, lat2, lon2)` | The great-circle distance in kilometers |
| `bearing(lat1, lon1, lat2, lon2)` | The initial bearing, 0 to 360 degrees from north |
| `contains(lats, lons, lat, lon)` | Whether a polygon contains a point |
| `areaKm2(lats, lons)` | A polygon's area in square kilometers |

A polygon is its points' latitudes and longitudes, in order, and does not cross the antimeridian. The Earth is a sphere of radius 6371.0088 km.

## Use

A project requires the module in `reasonr.yaml`:

```yaml
requires:
  github.com/tycheg/reasonr-geo: v0.1.0
```

The engine binary links the package `github.com/tycheg/reasonr-geo/native`: in a distribution's manifest it is one of its `plugins`, or `reasonr-build --host reasonrd` builds it as a binary plugin. `reasonrd` refuses to start a model whose native functions are not linked.

## Development

`make check` runs the package's tests and the test project `testdata/zones` on `reasonrd`.
