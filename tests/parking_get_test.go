package tests

import (
	"net/http"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/stretchr/testify/require"

	"parking/internal/http/dto"
	"parking/tests/helper"
)

//nolint:funlen
func Test_GetParking(t *testing.T) {
	testCases := []struct {
		name    string
		code    string
		address string
		want    bool
	}{
		{
			name: "get all parkings",
			want: true,
		},
		{
			name: "filter by code",
			code: "7077777",
			want: true,
		},
		{
			name:    "filter by address",
			address: "Test address",
			want:    true,
		},
		{
			name:    "filter by code and address",
			code:    "7077777",
			address: "Test address",
			want:    true,
		},
		{
			name: "not found by code",
			code: "non-existing-code",
		},
		{
			name:    "not found by address",
			address: "Non-existing address",
		},
		{
			name:    "not found by both filters",
			code:    "7077777",
			address: "Non-existing address",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			e := helper.NewHTTPExpect(t)

			request := dto.ParkingRequest{
				Code:     "7077777",
				Capacity: 101,
				Address:  "Test address",
			}

			created := createParking(t, e, request, http.StatusCreated)

			t.Cleanup(func() {
				deleteParking(t, e, created.ID.String(), http.StatusOK)
			})

			parkings := getManyParkings(
				t,
				e,
				tc.code,
				tc.address,
				http.StatusOK,
			)

			if tc.want {
				require.NotEmpty(t, parkings)

				for _, parking := range parkings {
					if tc.code != "" {
						require.Equal(t, tc.code, parking.Code)
					}
					if tc.address != "" {
						require.Equal(t, tc.address, parking.Address)
					}
				}
			} else {
				require.Empty(t, parkings)
			}
		})
	}
}

func getManyParkings(
	t *testing.T,
	e *httpexpect.Expect,
	code, address string,
	expectedStatus int,
) []dto.ParkingRequest {
	t.Helper()

	req := e.GET("/api/parking")
	if code != "" {
		req = req.WithQuery("code", code)
	}
	if address != "" {
		req = req.WithQuery("address", address)
	}

	resp := req.Expect().
		Status(expectedStatus).
		JSON().Object()

	var parkings []dto.ParkingRequest
	resp.Value("data").Decode(&parkings)

	return parkings
}

func getParking(
	t *testing.T,
	e *httpexpect.Expect,
	code, address string,
	expectedStatus int,
) *dto.ParkingRequest {
	t.Helper()

	parkings := getManyParkings(t, e, code, address, expectedStatus)

	if len(parkings) == 0 {
		return nil
	}

	return &parkings[0]
}
