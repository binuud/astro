package astroServer_test

import (
	"testing"

	astroV1 "github.com/binuud/astro/gen/go/v1/astro"
	"github.com/binuud/astro/pkg/servers/astroServer"
)

func Test_Create(t *testing.T) {
	in := &astroV1.UserCreateRequest{
		Metadata: &astroV1.Metadata{
			Name: "_test_one",
		},
		BirthData: &astroV1.BirthData{
			Tob: &astroV1.TobData{
				D:    04,
				M:    02,
				Y:    1978,
				Hour: 10,
				Min:  45,
				Sec:  0,
				Zone: "Asia/Kolkata",
			},
			Pob: &astroV1.PobData{
				City: "Chennai",
				Lat:  13.08,
				Long: 80.7,
			},
		},
	}
	astroObject, err := astroServer.CreateRecord(in)
	if err != nil {
		t.Errorf("error CreateRecord %v", err)
	}
	t.Logf("Created astro file %v", astroObject.Metadata.Name)

	in = &astroV1.UserCreateRequest{
		Metadata: &astroV1.Metadata{
			Name: "_test_two",
		},
		BirthData: &astroV1.BirthData{
			Tob: &astroV1.TobData{
				D:    01,
				M:    02,
				Y:    1978,
				Hour: 10,
				Min:  45,
				Sec:  0,
				Zone: "Asia/Kolkata",
			},
			Pob: &astroV1.PobData{
				City: "Chennai",
				Lat:  13.08,
				Long: 80.7,
			},
		},
	}
	astroObject, err = astroServer.CreateRecord(in)
	if err != nil {
		t.Errorf("error CreateRecord %v", err)
	}
	t.Logf("Created astro file %v", astroObject.Metadata.Name)
}

func Test_List(t *testing.T) {
	pagination := &astroV1.Pagination{
		PerPage: 20,
	}
	astroObjects, err := astroServer.ListRecords(pagination)
	if err != nil {
		t.Errorf("error ListRecords %v", err)
	}
	t.Logf("Listing astro files %v", len(astroObjects))
}
