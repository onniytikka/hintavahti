package prices

import (
	"context"
	"math"
	"time"
)

// Sample makes up realistic-looking prices for any day, so the app can run offline
// (PRICE_SOURCE=sample) and the screenshots don't depend on the live API.
// The numbers are fictional: cheap at night, a morning bump and an evening peak.
type Sample struct{}

// Fetch returns 15-minute prices for every interval between start and end.
func (Sample) Fetch(_ context.Context, _ string, start, end time.Time) ([]Price, error) {
	var out []Price
	for t := start; t.Before(end); t = t.Add(15 * time.Minute) {
		h := float64(t.In(Helsinki).Hour()) + float64(t.Minute())/60
		eur := 40 +
			35*math.Exp(-math.Pow(h-8, 2)/4) + // morning
			60*math.Exp(-math.Pow(h-18.5, 2)/5) - // evening peak
			25*math.Exp(-math.Pow(h-3.5, 2)/6) + // cheap night
			4*math.Sin(float64(t.Unix()/900)) // a little noise, same every run
		out = append(out, Price{StartsAt: t.UTC(), Hundredths: int64(math.Round(eur * 100))})
	}
	return out, nil
}
