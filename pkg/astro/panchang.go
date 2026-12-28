package astro

import (
	"fmt"
	"time"

	astroV1 "github.com/binuud/astro/gen/go/v1/astro"

	"github.com/sirupsen/logrus"
)

type Panchang struct {
	Transits      *astroV1.Transits
	PanchangMonth *astroV1.PanchangMonth
	InDate        *astroV1.TobData
}

func NewPanchang(year int32, month int32, day int32) (*Panchang, error) {

	transits, err := NewTransits(year, month)
	if err != nil {
		logrus.Errorf("Cannot prepare chart err(%v)", err)
	}

	transits.CalculateTransits()
	transits.Transits.Ephimeris = nil

	myPanchang := &Panchang{
		Transits: transits.Transits,
		InDate: &astroV1.TobData{
			D:    day,
			M:    month,
			Y:    year,
			Hour: 0,
			Min:  0,
			Sec:  0,
			Zone: "Asia/Kolkata",
		},
	}

	myPanchang.BuildPanchang()

	return myPanchang, nil
}

// BuildPanchang()
// from the calculated transits
// build the panchange structure for a month,
// this builds the month strcuture from an array of PanchangDay
func (p *Panchang) BuildPanchang() error {

	var err error
	zone, _ := time.LoadLocation(p.InDate.Zone)

	panchangMonth := &astroV1.PanchangMonth{
		Year:  p.InDate.Y,
		Month: p.InDate.M,
		Zone:  p.InDate.Zone,
		Days:  make([]*astroV1.PanchangDay, 0),
	}

	// create the array for required dates
	p.InDate, err = MakeBirthTob(p.InDate)
	if err != nil {
		return err
	}

	startTime := p.InDate.Tobtime.AsTime()
	dayCount := 1

	curStarIndex := 0
	curTithiIndex := 0
	curYogaIndex := 0
	curKaranasIndex := 0
	curPaadaIndex := 0
	curRasiIndex := 0

	// from Transits, put transits in buckets of days

	for {
		// iterate over each day in a month

		var stars []*astroV1.Transit
		var tithis []*astroV1.Transit
		var yogas []*astroV1.Transit
		var karanas []*astroV1.Transit
		var paadas []*astroV1.Transit
		var rasis []*astroV1.Transit

		// endtime is 24 hrs plus start time
		endTime := startTime.Add(time.Hour * 24)

		curStarIndex, stars = p.GetTransitingObjects(curStarIndex, startTime, endTime, p.Transits.Stars)
		curTithiIndex, tithis = p.GetTransitingObjects(curTithiIndex, startTime, endTime, p.Transits.Tithis)
		curYogaIndex, yogas = p.GetTransitingObjects(curYogaIndex, startTime, endTime, p.Transits.Yogas)
		curKaranasIndex, karanas = p.GetTransitingObjects(curKaranasIndex, startTime, endTime, p.Transits.Karanas)
		curPaadaIndex, paadas = p.GetTransitingObjects(curPaadaIndex, startTime, endTime, p.Transits.Paadas)
		curRasiIndex, rasis = p.GetTransitingObjects(curRasiIndex, startTime, endTime, p.Transits.Rasis)

		panchangDay := &astroV1.PanchangDay{
			Year:    int32(startTime.In(zone).Year()),
			Month:   int32(startTime.In(zone).Month()),
			Day:     int32(startTime.In(zone).Day()),
			Weekday: int32(startTime.In(zone).Weekday()),
			Zone:    p.InDate.Zone,
			Stars:   stars,
			Tithis:  tithis,
			Yogas:   yogas,
			Karanas: karanas,
			Paadas:  paadas,
			Rasis:   rasis,
		}

		ProcessPanchangDay(panchangDay)
		p.SetPlanetsData(panchangDay)
		panchangMonth.Days = append(panchangMonth.Days, panchangDay)

		dayCount++
		startTime = startTime.Add(time.Hour * 24)

		if int32(startTime.In(zone).Month()) != p.InDate.M {
			break
		}
	}

	p.PanchangMonth = panchangMonth

	return nil

}

func (p *Panchang) PrintMonth() {
	zone, _ := time.LoadLocation(p.InDate.Zone)
	for _, day := range p.PanchangMonth.Days {
		if p.InDate.M != day.Month {
			break
		}
		fmt.Printf("\n\n Day               %10s %d", WEEKDAYS[day.Weekday], day.Day)
		for _, rasi := range day.Rasis {
			fmt.Printf("\n  Rasi   %2d %25s  %v", rasi.Name, RASI_NAMES[rasi.Name], rasi.Transit.AsTime().In(zone).Format("Jan 02, 03:04 PM"))
		}
		for _, star := range day.Stars {
			fmt.Printf("\n  Star    %2d %25s  %v", star.Name, STAR_NAMES[star.Name], star.Transit.AsTime().In(zone).Format("Jan 02, 03:04 PM"))
			if star.Yoga.GetYogaStarWeekday() != nil {
				fmt.Printf("\n   Yoga (%v) (%v)", star.Yoga.GetYogaStarWeekday().Name, star.Yoga.GetYogaStarWeekday().Nature)
			}

		}
		for _, paada := range day.Paadas {
			fmt.Printf("\n  Paada   %2d %25s  %v", paada.Name%9+1, RASI_NAMES[paada.Name/9], paada.Transit.AsTime().In(zone).Format(time.Kitchen))
		}
		for _, tithi := range day.Tithis {
			fmt.Printf("\n  Tithi   %2d %25s  %v", tithi.Name, TITHI_NAMES[tithi.Name], tithi.Transit.AsTime().In(zone).Format(time.Kitchen))
		}
		for _, yoga := range day.Yogas {
			fmt.Printf("\n  Yoga    %2d %25s  %v", yoga.Name, YOGA_NAMES[yoga.Name], yoga.Transit.AsTime().In(zone).Format(time.Kitchen))
		}
		for _, karana := range day.Karanas {
			fmt.Printf("\n  Karana  %2d %25s  %v", karana.Name, KARANA_NAMES[karana.Name], karana.Transit.AsTime().In(zone).Format(time.Kitchen))
		}

		fmt.Printf("\n  Tags   %v\n\n", day.Tags)
		fmt.Println()
		// if day.Day > 2 {
		// 	break
		// }
	}
}

// GetTransitingObjects()
// get transit times of the object of interest in the given day, between start and endtime
func (p *Panchang) GetTransitingObjects(curIndex int, startTime time.Time, endTime time.Time, transits []*astroV1.Transit) (int, []*astroV1.Transit) {

	// zone, _ := time.LoadLocation(p.InDate.Zone)
	newTransits := make([]*astroV1.Transit, 0)
	safeCounter := 0

	// add last Transit item by default
	// we will not display transit time for this
	// need to handle for day 1 of month seperately
	if curIndex > 0 {
		lastTransit := CloneTransit(transits[curIndex-1])
		newTransits = append(newTransits, lastTransit)
	} else {
		// now when curIndex = 0
		// iterate through the transits, to find the closest transit point
		// before the startTime
		// this is only for the first of month
		for {

			safeCounter++
			if safeCounter > 24 {
				break
			}
			if transits[curIndex].Transit.AsTime().Equal(startTime) {
				curIndex--
				break
			}
			if transits[curIndex].Transit.AsTime().After(startTime) {
				break
			}
			curIndex++
		}
		if curIndex < 0 {
			curIndex = 0
		}
		// append the last closest transit
		if curIndex > 0 {
			lastTransit := CloneTransit(transits[curIndex-1])
			newTransits = append(newTransits, lastTransit)
		}

	}
	safeCounter = 0
	for {

		safeCounter++
		if safeCounter > 24 {
			break
		}

		if curIndex >= len(transits) {
			break
		}

		// fmt.Printf(" Checking item %d @ %v  %v <== ==> %v\n", transits[curIndex].Name, transits[curIndex].Transit.AsTime(), startTime, endTime)

		if transits[curIndex].Transit.AsTime().After(startTime) || transits[curIndex].Transit.AsTime().Equal(startTime) {
			if transits[curIndex].Transit.AsTime().Before(endTime) {
				// fmt.Printf(" item %s @ %v \n", transits[curIndex].Name, transits[curIndex].Transit.AsTime().In(zone))
				newTransits = append(newTransits, transits[curIndex])
			} else {
				break
			}
		}
		curIndex++

	}
	return curIndex, newTransits
}

func (p *Panchang) SetPlanetsData(astroDay *astroV1.PanchangDay) {
	chart, err := NewAstroChart(&astroV1.BirthData{
		Tob: &astroV1.TobData{
			D:    astroDay.Day,
			M:    astroDay.Month,
			Y:    astroDay.Year,
			Hour: 12,
			Min:  00,
			Sec:  00,
			Zone: "Asia/Kolkata",
		},
		Pob: &astroV1.PobData{
			City: "Chennai",
			Lat:  13.08,
			Long: 80.7,
		},
	})
	if err != nil {
		logrus.Fatalf("Cannot prepare chart err(%v)", err)
	}
	planetNames := []string{"asc", "sun", "moon", "mars", "mercury", "jupiter", "venus", "saturn", "rahu", "ketu", "neptune", "uranus", "pluto"}
	lng := make([]float32, len(planetNames))
	dec := make([]float32, len(planetNames))
	lat := make([]float32, len(planetNames))
	speed := make([]float32, len(planetNames))
	count := 0
	for _, planetName := range planetNames {
		planet := chart.Planets.PlanetsMap[planetName]
		lng[count] = float32(planet.Longitude)
		lat[count] = float32(planet.Latitude)
		dec[count] = float32(planet.Declination)
		speed[count] = float32(planet.Speed)
		count++
	}
	astroDay.Planets = &astroV1.PlanetData{
		Lng:   lng,
		Lat:   lat,
		Dec:   dec,
		Speed: speed,
	}

}
