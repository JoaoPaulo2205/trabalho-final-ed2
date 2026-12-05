package osm

import "math"

const EarthRadiusMeters = 6371000.0

func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	phi1 := toRadians(lat1)
	phi2 := toRadians(lat2)
	deltaPhi := toRadians(lat2 - lat1)
	deltaLambda := toRadians(lon2 - lon1)

	sinHalfDeltaPhi := math.Sin(deltaPhi / 2)
	sinHalfDeltaLambda := math.Sin(deltaLambda / 2)

	a := sinHalfDeltaPhi*sinHalfDeltaPhi +
		math.Cos(phi1)*math.Cos(phi2)*sinHalfDeltaLambda*sinHalfDeltaLambda
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return EarthRadiusMeters * c
}

func toRadians(degrees float64) float64 {
	return degrees * math.Pi / 180
}
