package tests

import (
	"net/http"
	"testing"

	"github.com/gavv/httpexpect/v2"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"parking/internal/domain"
	"parking/internal/http/dto"
	"parking/internal/lib/api/response"
	"parking/tests/helper"
)

//nolint:funlen
func Test_CreateParking(t *testing.T) {
	testCases := []struct {
		name           string
		request        dto.ParkingRequest
		expectedStatus int
	}{
		{
			name: "success",
			request: dto.ParkingRequest{
				Code:     "707",
				Capacity: 101,
				Address:  mock.Anything,
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "capacity < 0",
			request: dto.ParkingRequest{
				Code:     "701",
				Capacity: -200,
				Address:  mock.Anything,
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "without code",
			request: dto.ParkingRequest{
				Capacity: 200,
				Address:  mock.Anything,
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "without capacity",
			request: dto.ParkingRequest{
				Code:    "702",
				Address: mock.Anything,
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "without address",
			request: dto.ParkingRequest{
				Code:     "703",
				Capacity: 100,
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			e := helper.NewHTTPExpect(t)

			parking := createParking(t, e, tc.request, tc.expectedStatus)

			t.Cleanup(func() {
				if tc.expectedStatus == http.StatusCreated {
					deleteParking(t, e, parking.ID.String(), http.StatusOK)
				}
			})

			if tc.expectedStatus >= http.StatusBadRequest {
				return
			}

			require.Equal(t, tc.request.Code, parking.Code)
			require.Equal(t, tc.request.Capacity, parking.Capacity)
			require.Equal(t, tc.request.Address, parking.Address)

			parkingGet := getParking(t, e, tc.request.Code, tc.request.Address, http.StatusOK)
			require.Equal(t, parking.Address, parkingGet.Address)
			require.Equal(t, parking.Code, parkingGet.Code)
			require.Equal(t, parking.Capacity, parkingGet.Capacity)
		})
	}
}

func createParking(
	t *testing.T,
	e *httpexpect.Expect,
	req dto.ParkingRequest,
	expectedStatus int,
) *domain.Parking {
	t.Helper()

	resp := e.POST("/api/parking").
		WithJSON(req).
		Expect().
		Status(expectedStatus).
		JSON().Object()

	if expectedStatus >= http.StatusBadRequest {
		resp.Value("status").String().IsEqual(response.StatusError)

		return nil
	}

	var parking domain.Parking
	resp.Value("data").Decode(&parking)

	return &parking
}
